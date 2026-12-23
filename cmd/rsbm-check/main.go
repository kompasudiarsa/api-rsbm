// Jhon | 2026-12-23 08:50 WITA | TAMBAH: Diagnosis konfigurasi DB tanpa menampilkan nilai ENV atau data pasien.
package main

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"net"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"rsbm.local/smart-api/internal/service"
)

func state(value string) string {
	if value == "" {
		return "empty"
	}
	if strings.HasPrefix(strings.ToUpper(value), "ISI_") || strings.HasPrefix(strings.ToUpper(value), "CHANGE_ME") {
		return "placeholder"
	}
	return "filled"
}

func main() {
	r := map[string]any{"connection_test": "not_attempted", "mode": "unknown"}
	emit := func() { _ = json.NewEncoder(os.Stdout).Encode(r) }
	if err := service.LoadEnv(".env", true); err != nil {
		r["env_status"] = "invalid_or_unreadable"
		emit()
		return
	}
	r["env_status"] = "loaded"
	fields := map[string]string{}
	for _, key := range []string{"DB_HOST", "DB_PORT", "DB_DATABASE", "DB_USERNAME", "DB_USER", "DB_PASSWORD", "DB_SSLMODE", "DB_SSLROOTCERT", "RSBM_DATABASE_URL"} {
		fields[key] = state(os.Getenv(key))
	}
	r["fields"] = fields
	var c service.Config
	raw, err := os.ReadFile("config/local.json")
	if err != nil {
		r["config_status"] = "unreadable"
		emit()
		return
	}
	if json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &c) != nil {
		r["config_status"] = "invalid"
		emit()
		return
	}
	r["config_status"] = "readable"
	r["mode"] = c.Mode
	missing := []string{}
	for _, client := range c.Clients {
		if client.ProfileID <= 0 {
			missing = append(missing, "profile_id")
		}
		if len(client.OutpatientDepartments) == 0 {
			missing = append(missing, "outpatient_departments")
		}
		if len(client.InpatientDepartments) == 0 {
			missing = append(missing, "inpatient_departments")
		}
		if len(client.VisitorDepartments) == 0 {
			missing = append(missing, "visitor_departments")
		}
	}
	r["missing_mapping"] = missing
	dsn, err := service.DatabaseURL(c.DatabaseEnv, os.Getenv)
	if err != nil {
		r["database_config"] = "incomplete_or_invalid"
		emit()
		return
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		r["database_config"] = "invalid"
		emit()
		return
	}
	if state(cfg.Host) != "filled" || state(cfg.Database) != "filled" || state(cfg.User) != "filled" || state(cfg.Password) != "filled" {
		r["database_config"] = "placeholder_or_empty"
		emit()
		return
	}
	r["database_config"] = "complete"
	db, err := service.OpenPostgres(dsn)
	if err != nil {
		r["connection_test"] = "invalid_config"
		emit()
		return
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if err := db.Ready(ctx); err != nil {
		var pg *pgconn.PgError
		var dns *net.DNSError
		var unknown x509.UnknownAuthorityError
		var mismatch x509.HostnameError
		category := "connection_failed"
		switch {
		case errors.As(err, &pg):
			category = "postgres_sqlstate_" + pg.Code
		case errors.As(err, &dns):
			category = "dns_failed"
		case errors.As(err, &unknown):
			category = "tls_untrusted_ca"
		case errors.As(err, &mismatch):
			category = "tls_hostname_mismatch"
		case errors.Is(err, context.DeadlineExceeded):
			category = "connection_timeout"
		default:
			message := strings.ToLower(err.Error())
			switch {
			case strings.Contains(message, "server refused tls"):
				category = "server_does_not_offer_tls"
			case strings.Contains(message, "certificate"):
				category = "tls_certificate_validation_failed"
			case strings.Contains(message, "refused"):
				category = "connection_refused"
			case strings.Contains(message, "timeout"):
				category = "connection_timeout"
			}
		}
		r["connection_error_category"] = category
		r["connection_test"] = "failed_no_credentials_logged"
		emit()
		return
	}
	r["connection_test"] = "connected_read_only_session"
	emit()
}
