// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Konfigurasi tanpa kredensial inline; validasi gagal-tertutup.
package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
)

func LoadConfig(r io.Reader, getenv func(string) string) (Config, error) {
	var c Config
	raw, readErr := io.ReadAll(io.LimitReader(r, 1<<20))
	if readErr != nil {
		return c, errors.New("konfigurasi tidak dapat dibaca")
	}
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, errors.New("konfigurasi JSON tidak valid")
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return c, errors.New("konfigurasi harus satu objek JSON")
	}
	if c.Mode != "demo" && c.Mode != "postgres" {
		return c, errors.New("mode harus demo atau postgres")
	}
	if c.Listen == "" {
		c.Listen = "127.0.0.1:8088"
	}
	if _, _, err := net.SplitHostPort(c.Listen); err != nil {
		return c, errors.New("listen harus host:port")
	}
	c.PublicBaseURL = strings.TrimRight(c.PublicBaseURL, "/")
	u, err := url.Parse(c.PublicBaseURL)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return c, errors.New("public_base_url harus origin tanpa path/query/kredensial")
	}
	// Jhon | 2026-12-23 09:05 WITA | UBAH: HTTP development hanya jika origin dan listener sama-sama loopback, termasuk repository nyata.
	listenHost, _, _ := net.SplitHostPort(c.Listen)
	loopback := func(host string) bool {
		ip := net.ParseIP(host)
		return host == "localhost" || (ip != nil && ip.IsLoopback())
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback(u.Hostname()) && loopback(listenHost)) {
		return c, errors.New("HTTPS wajib kecuali development loopback")
	}
	if c.MaxDays == 0 {
		c.MaxDays = 3660
	}
	if c.MaxBuckets == 0 {
		c.MaxBuckets = 400
	}
	if c.QueryTimeoutSeconds == 0 {
		c.QueryTimeoutSeconds = 8
	}
	if c.RequestsPerMinute == 0 {
		c.RequestsPerMinute = 120
	}
	if c.MaxDays < 1 || c.MaxDays > 36600 || c.MaxBuckets < 1 || c.MaxBuckets > 1000 || c.QueryTimeoutSeconds < 1 || c.QueryTimeoutSeconds > 30 || c.RequestsPerMinute < 1 {
		return c, errors.New("batas konfigurasi tidak valid")
	}
	if len(c.Clients) == 0 {
		return c, errors.New("minimal satu client wajib dikonfigurasi")
	}
	ids := map[string]bool{}
	tokens := map[string]bool{}
	for i := range c.Clients {
		v := &c.Clients[i]
		if v.ID == "" || ids[v.ID] || strings.ContainsAny(v.ID, "\n\r\t") {
			return c, errors.New("client id kosong/duplikat/tidak valid")
		}
		ids[v.ID] = true
		if v.TokenEnv == "" {
			return c, errors.New("token_env wajib diisi")
		}
		v.token = getenv(v.TokenEnv)
		if len(v.token) < 32 || strings.ContainsAny(v.token, " \t\r\n") {
			return c, fmt.Errorf("token client %s wajib minimal 32 karakter tanpa whitespace", v.ID)
		}
		if tokens[v.token] {
			return c, errors.New("token antarclient harus berbeda")
		}
		tokens[v.token] = true
		if v.PreviousTokenEnv != "" {
			v.previousToken = getenv(v.PreviousTokenEnv)
			if v.previousToken != "" {
				if len(v.previousToken) < 32 || strings.ContainsAny(v.previousToken, " \t\r\n") || tokens[v.previousToken] {
					return c, errors.New("previous token tidak valid/duplikat")
				}
				tokens[v.previousToken] = true
			}
		}
		if len(v.Scopes) == 0 {
			return c, errors.New("client scopes wajib diisi")
		}
		for _, scope := range v.Scopes {
			valid := scope == "dashboard:read"
			for _, n := range chartNames {
				valid = valid || scope == "chart:"+n
			}
			if !valid {
				return c, errors.New("scope tidak dikenal")
			}
		}
		if c.Mode == "postgres" && (v.ProfileID <= 0 || len(v.OutpatientDepartments) == 0 || len(v.InpatientDepartments) == 0 || len(v.VisitorDepartments) == 0) {
			return c, errors.New("profile dan daftar departemen RS wajib untuk mode postgres")
		}
		for _, list := range [][]int64{v.OutpatientDepartments, v.InpatientDepartments, v.VisitorDepartments} {
			for _, id := range list {
				if id <= 0 {
					return c, errors.New("ID departemen harus positif")
				}
			}
		}
		for _, a := range v.OutpatientDepartments {
			for _, b := range v.InpatientDepartments {
				if a == b {
					return c, errors.New("departemen RJ/RI tidak boleh tumpang tindih")
				}
			}
		}
	}
	// Jhon | 2026-12-23 08:38 WITA | UBAH: Validasi DSN ENV atau field DB_* dari dotenv.
	if c.Mode == "postgres" {
		if _, err := DatabaseURL(c.DatabaseEnv, getenv); err != nil {
			return c, err
		}
	}
	return c, nil
}

func ConfigFile(name string) (Config, error) {
	f, err := os.Open(name)
	if err != nil {
		return Config{}, errors.New("file konfigurasi tidak dapat dibuka")
	}
	defer f.Close()
	return LoadConfig(f, os.Getenv)
}
