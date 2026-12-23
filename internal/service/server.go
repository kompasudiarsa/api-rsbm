// Jhon | 2026-12-22 22:24 WITA | TAMBAH: HTTP API SMART, Bearer per client, scopes, rate limit dan JSON errors.
package service

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed assets/docs.html assets/openapi.json
var assets embed.FS

type limit struct {
	start time.Time
	count int
}
type Server struct {
	cfg    Config
	repo   Repository
	now    func() time.Time
	mu     sync.Mutex
	limits map[string]limit
	logger *slog.Logger
}

func NewServer(c Config, r Repository, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{cfg: c, repo: r, now: time.Now, limits: map[string]limit{}, logger: logger}
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIError{status, message})
}
func (s *Server) authenticate(r *http.Request) (Client, bool) {
	headers := r.Header.Values("Authorization")
	if len(headers) != 1 {
		return Client{}, false
	}
	fields := strings.Fields(headers[0])
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return Client{}, false
	}
	sum := sha256.Sum256([]byte(fields[1]))
	for _, c := range s.cfg.Clients {
		a := sha256.Sum256([]byte(c.token))
		b := sha256.Sum256([]byte(c.previousToken))
		ok := subtle.ConstantTimeCompare(sum[:], a[:])
		old := subtle.ConstantTimeCompare(sum[:], b[:])
		if c.token != "" && (ok == 1 || (c.previousToken != "" && old == 1)) {
			return c, true
		}
	}
	return Client{}, false
}
func hasScope(c Client, scope string) bool {
	for _, v := range c.Scopes {
		if v == scope {
			return true
		}
	}
	return false
}
func (s *Server) allowed(c Client) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	v := s.limits[c.ID]
	if v.start.IsZero() || now.Sub(v.start) >= time.Minute {
		v = limit{start: now}
	}
	v.count++
	s.limits[c.ID] = v
	return v.count <= s.cfg.RequestsPerMinute
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-RSBM-Data-Mode", s.cfg.Mode)
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		fail(w, 405, "Method tidak diizinkan")
		return
	}
	if r.URL.Path == "/healthz" {
		writeJSON(w, 200, map[string]string{"status": "ok"})
		return
	}
	if r.URL.Path == "/docs" || r.URL.Path == "/openapi.json" {
		name, kind := "assets/docs.html", "text/html; charset=utf-8"
		if r.URL.Path == "/openapi.json" {
			name, kind = "assets/openapi.json", "application/json; charset=utf-8"
		}
		body, _ := assets.ReadFile(name)
		w.Header().Set("Content-Type", kind)
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		w.WriteHeader(200)
		_, _ = w.Write(body)
		return
	}
	client, ok := s.authenticate(r)
	if !ok {
		w.Header().Set("WWW-Authenticate", `Bearer realm="rsbm-smart"`)
		fail(w, 401, "Autentikasi diperlukan atau token tidak valid")
		return
	}
	if !s.allowed(client) {
		w.Header().Set("Retry-After", "60")
		fail(w, 429, "Batas permintaan terlampaui")
		return
	}
	q, err := parseQuery(r.URL.RawQuery)
	if err != nil {
		fail(w, 400, "Query tidak valid")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(s.cfg.QueryTimeoutSeconds)*time.Second)
	defer cancel()
	if r.URL.Path == "/readyz" {
		if len(q) > 0 {
			fail(w, 400, "Query tidak didukung")
			return
		}
		if err := s.repo.Ready(ctx); err != nil {
			fail(w, 503, "Sumber data belum siap")
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ready", "mode": s.cfg.Mode})
		return
	}
	name := ""
	scope := ""
	realtime := false
	isDashboard := false
	switch r.URL.Path {
	case prefix + "dashboards/pelayanan":
		scope = "dashboard:read"
		isDashboard = true
	case prefix + "dashboards/tempat-tidur":
		scope = "dashboard:read"
		isDashboard = true
		realtime = true
	default:
		for _, n := range chartNames {
			if r.URL.Path == prefix+"charts/"+n {
				name = n
				scope = "chart:" + n
				realtime = n == "tempat-tidur"
				break
			}
		}
	}
	if scope == "" {
		fail(w, 404, "Endpoint tidak ditemukan")
		return
	}
	if !hasScope(client, scope) {
		fail(w, 403, "Client tidak berhak mengakses endpoint ini")
		return
	}
	p, err := ParsePeriod(q, s.now(), realtime, s.cfg.MaxDays, s.cfg.MaxBuckets)
	if err != nil {
		fail(w, 400, ErrPeriod.Error())
		return
	}
	if isDashboard {
		d := dashboard(s.cfg.PublicBaseURL, realtime)
		filtered := []Chart{}
		for _, c := range d.Charts {
			n := c.URL[strings.LastIndex(c.URL, "/")+1:]
			if hasScope(client, "chart:"+n) {
				filtered = append(filtered, c)
			}
		}
		d.Charts = filtered
		if len(d.Charts) == 0 {
			fail(w, 403, "Tidak ada chart yang diizinkan")
			return
		}
		writeJSON(w, 200, Envelope{d})
		return
	}
	start := time.Now()
	data, err := s.repo.Chart(ctx, name, client, p)
	if err != nil {
		s.logger.Warn("chart unavailable", "client", client.ID, "chart", name, "duration_ms", time.Since(start).Milliseconds())
		fail(w, 503, "Sumber data tidak tersedia atau melewati batas waktu")
		return
	}
	s.logger.Info("chart served", "client", client.ID, "chart", name, "duration_ms", time.Since(start).Milliseconds())
	writeJSON(w, 200, Envelope{data})
}
