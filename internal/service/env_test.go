// Jhon | 2026-12-23 08:38 WITA | TAMBAH: ENV file, precedence, password khusus dan error tanpa kebocoran nilai.
package service

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.env")
	key := "RSBM_ENV_TEST_VALUE"
	t.Setenv(key, "from-process")
	if err := os.WriteFile(path, []byte("\xef\xbb\xbf"+key+"='from-file'\r\nRSBM_ENV_TEST_SPECIAL='a$# b@:/%?&'\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	os.Unsetenv("RSBM_ENV_TEST_SPECIAL")
	t.Cleanup(func() { os.Unsetenv("RSBM_ENV_TEST_SPECIAL") })
	if err := LoadEnv(path, true); err != nil {
		t.Fatal(err)
	}
	if os.Getenv(key) != "from-process" || os.Getenv("RSBM_ENV_TEST_SPECIAL") != "a$# b@:/%?&" {
		t.Fatal("dotenv value/precedence failed")
	}
	if LoadEnv(path+"-missing", false) != nil || LoadEnv(path+"-missing", true) == nil {
		t.Fatal("missing file behavior")
	}
	if err := os.WriteFile(path, []byte("BAD SECRET_SHOULD_NOT_APPEAR='broken"), 0600); err != nil {
		t.Fatal(err)
	}
	err := LoadEnv(path, true)
	if err == nil || strings.Contains(err.Error(), "SECRET_SHOULD_NOT_APPEAR") {
		t.Fatal("parser error leaked or accepted")
	}
}
func TestDatabaseFields(t *testing.T) {
	values := map[string]string{"DB_HOST": "::1", "DB_DATABASE": "rsbm development", "DB_USERNAME": "reader@tenant", "DB_PASSWORD": "a$# b@:/%?&"}
	get := func(k string) string { return values[k] }
	dsn, err := DatabaseURL("", get)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid URL")
	}
	pw, _ := u.User.Password()
	if pw != values["DB_PASSWORD"] || u.User.Username() != values["DB_USERNAME"] || u.Port() != "5432" || u.Query().Get("sslmode") != "verify-full" {
		t.Fatal("URL encoding/defaults failed")
	}
	values["DB_PORT"] = "bad"
	if _, err = DatabaseURL("", get); err == nil {
		t.Fatal("invalid port accepted")
	}
	delete(values, "DB_PORT")
	values["DB_SSLMODE"] = "invalid"
	if _, err = DatabaseURL("", get); err == nil {
		t.Fatal("invalid TLS mode accepted")
	}
	delete(values, "DB_SSLMODE")
	values["DB_PASSWORD"] = ""
	if _, err = DatabaseURL("", get); err == nil {
		t.Fatal("missing password accepted")
	}
	values["CUSTOM_DSN"] = "synthetic-direct-dsn"
	if actual, err := DatabaseURL("CUSTOM_DSN", get); err != nil || actual != values["CUSTOM_DSN"] {
		t.Fatal("legacy DSN precedence failed")
	}
}
