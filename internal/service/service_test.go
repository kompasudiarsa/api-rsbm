// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Tes kontrak HTTP, periode, saldo dan isolasi client.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

const testToken = "synthetic-test-token-not-a-real-secret-0001"

func testConfig(t *testing.T) Config {
	t.Helper()
	f, e := os.Open("../../config/demo.example.json")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	c, e := LoadConfig(f, func(name string) string {
		if name == "RSBM_SMART_TOKEN" {
			return testToken
		}
		return ""
	})
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func testServer(t *testing.T, repo Repository) *Server {
	t.Helper()
	s := NewServer(testConfig(t), repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.now = func() time.Time { return time.Date(2026, 12, 22, 12, 0, 0, 0, WITA) }
	return s
}
func request(s *Server, path, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}
func TestNineEndpoints(t *testing.T) {
	s := testServer(t, Demo{})
	for _, n := range append([]string{"dashboards/pelayanan", "dashboards/tempat-tidur"}, func() []string {
		v := []string{}
		for _, n := range chartNames {
			v = append(v, "charts/"+n)
		}
		return v
	}()...) {
		t.Run(n, func(t *testing.T) {
			query := "?start_date=2026-12-20&end_date=2026-12-22"
			if strings.Contains(n, "tempat-tidur") {
				query = ""
			}
			w := request(s, prefix+n+query, testToken)
			if w.Code != 200 {
				t.Fatalf("%d: %s", w.Code, w.Body)
			}
			var body struct{ Data json.RawMessage }
			if json.Unmarshal(w.Body.Bytes(), &body) != nil || len(body.Data) == 0 {
				t.Fatal("missing data")
			}
			if w.Header().Get("X-RSBM-Data-Mode") != "demo" {
				t.Fatal("unmarked demo")
			}
			if strings.Contains(w.Body.String(), "jenis-pelayanan") {
				t.Fatal("removed chart returned")
			}
		})
	}
}
func TestAuthScopeErrorsAndRateLimit(t *testing.T) {
	s := testServer(t, Demo{})
	for _, token := range []string{"", "wrong"} {
		if got := request(s, prefix+"charts/tren-ranap", token); got.Code != 401 {
			t.Fatal(got.Code)
		}
	}
	s.cfg.Clients[0].Scopes = []string{"chart:tren-rajal"}
	if request(s, prefix+"charts/tren-ranap", testToken).Code != 403 {
		t.Fatal("scope bypass")
	}
	s.cfg.Clients[0].previousToken = "synthetic-old-token-0000000000000000"
	if request(s, prefix+"charts/tren-rajal", s.cfg.Clients[0].previousToken).Code != 200 {
		t.Fatal("rotation failed")
	}
	s.cfg.RequestsPerMinute = 1
	s.limits = map[string]limit{}
	if request(s, prefix+"charts/tren-rajal", testToken).Code != 200 || request(s, prefix+"charts/tren-rajal", testToken).Code != 429 {
		t.Fatal("rate limit failed")
	}
}
func TestHTTPValidation(t *testing.T) {
	s := testServer(t, Demo{})
	for _, tc := range []struct {
		path   string
		status int
	}{{prefix + "charts/tren-rajal?start_date=bad&end_date=2026-01-01", 400}, {prefix + "charts/tempat-tidur?year=2026", 400}, {prefix + "charts/tren-rajal?kdprofile=99", 400}, {prefix + "charts/tren-rajal?token=anything", 400}, {prefix + "charts/tren-rajal?date=%xx", 400}, {prefix + "charts/jenis-pelayanan", 404}} {
		w := request(s, tc.path, testToken)
		if w.Code != tc.status {
			t.Fatalf("%s: %d", tc.path, w.Code)
		}
		var e APIError
		if json.Unmarshal(w.Body.Bytes(), &e) != nil || e.Code != tc.status || e.Message == "" {
			t.Fatal("not JSON error")
		}
	}
	r := httptest.NewRequest("POST", prefix+"charts/tren-rajal", nil)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}
func TestPeriods(t *testing.T) {
	now := time.Date(2026, 12, 21, 17, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		q, first, last string
		bad            bool
	}{{"", "2026-12-22", "2026-12-22", false}, {"date=2024-02-29", "2024-02-29", "2024-02-29", false}, {"start_month=2026-01&end_month=2026-03", "2026-01", "2026-03", false}, {"start_year=2024&end_year=2026", "2024", "2026", false}, {"start_date=2026-12-20&end_date=2026-12-22", "2026-12-20", "2026-12-22", false}, {"date=2026-02-29", "", "", true}, {"year=2026&date=2026-12-22", "", "", true}, {"date=2026-12-22&date=2026-12-21", "", "", true}, {"start_date=2026-12-22", "", "", true}, {"start_date=2026-12-23&end_date=2026-12-22", "", "", true}, {"start_date=2020-01-01&end_date=2026-01-01", "", "", true}, {"year=10000", "", "", true}} {
		t.Run(tc.q, func(t *testing.T) {
			q, _ := url.ParseQuery(tc.q)
			p, e := ParsePeriod(q, now, false, 3660, 400)
			if tc.bad {
				if e == nil {
					t.Fatal("accepted bad period")
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			cats := p.Categories()
			if cats[0] != tc.first || cats[len(cats)-1] != tc.last {
				t.Fatal(cats)
			}
		})
	}
}
func TestBalanceAndMonthlyStock(t *testing.T) {
	p, _ := ParsePeriod(url.Values{"start_date": {"2026-12-20"}, "end_date": {"2026-12-22"}}, time.Now(), false, 3660, 400)
	d, e := trend(p, []Daily{{C: 40}, {Day: "2026-12-20", A: 12, B: 9}, {Day: "2026-12-22", A: 8, B: 7}}, true)
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprint(d.Series[2].Data) != "[43 43 44]" {
		t.Fatal(d)
	}
	p, _ = ParsePeriod(url.Values{"month": {"2026-12"}}, time.Now(), false, 3660, 400)
	d, e = trend(p, []Daily{{C: 40}, {Day: "2026-12-20", A: 12, B: 9}, {Day: "2026-12-22", A: 8, B: 7}}, true)
	if e != nil || fmt.Sprint(d.Series[2].Data) != "[44]" || fmt.Sprint(d.Series[0].Data) != "[20]" {
		t.Fatal(d, e)
	}
	_, e = trend(p, []Daily{{Day: "2026-12-20", B: 99}}, true)
	if e == nil {
		t.Fatal("negative balance hidden")
	}
}

type tenantRepo struct {
	seen    int64
	failure bool
}

func (r *tenantRepo) Ready(context.Context) error { return nil }
func (r *tenantRepo) Chart(_ context.Context, _ string, c Client, _ Period) (Data, error) {
	r.seen = c.ProfileID
	if r.failure {
		return Data{}, errors.New("SENSITIVE_DSN_SHOULD_NOT_LEAK")
	}
	return Data{Series: []Series{{Label: "Tenant", Data: c.ProfileID}}}, nil
}
func TestTenantAndFailure(t *testing.T) {
	repo := &tenantRepo{}
	s := testServer(t, repo)
	s.cfg.Clients[0].ProfileID = 77
	w := request(s, prefix+"charts/pengunjung?date=2026-12-22", testToken)
	if w.Code != 200 || repo.seen != 77 {
		t.Fatal("client profile not propagated")
	}
	repo.failure = true
	w = request(s, prefix+"charts/pengunjung", testToken)
	if w.Code != 503 || strings.Contains(w.Body.String(), "SENSITIVE") {
		t.Fatal("failure leaked or masked")
	}
}
func TestConfigFailClosed(t *testing.T) {
	body, e := os.ReadFile("../../config/demo.example.json")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = LoadConfig(strings.NewReader(string(body)), func(string) string { return "" }); e == nil {
		t.Fatal("missing token accepted")
	}
	bad := strings.Replace(string(body), "\"mode\":\"demo\"", "\"mode\":\"invalid\"", 1)
	if _, e = LoadConfig(strings.NewReader(bad), func(string) string { return testToken }); e == nil {
		t.Fatal("invalid mode accepted")
	}
}
