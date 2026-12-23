// Jhon | 2026-12-23 08:38 WITA | TAMBAH: File dotenv opsional; koneksi PostgreSQL dari field ENV tanpa membocorkan rahasia.
package service

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// LoadEnv tidak menimpa environment proses yang sudah disediakan operator/runner.
// Error parser sengaja tidak diteruskan karena dapat memuat baris dengan password.
func LoadEnv(path string, required bool) error {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		if !required && errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return errors.New("file ENV tidak dapat dibuka")
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 {
		return errors.New("file ENV tidak dapat dibaca atau terlalu besar")
	}
	values, err := godotenv.Unmarshal(string(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})))
	if err != nil {
		return errors.New("format file ENV tidak valid")
	}
	for key, value := range values {
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, value); err != nil {
				return errors.New("variabel ENV tidak valid")
			}
		}
	}
	return nil
}

// DatabaseURL mempertahankan DSN lama bila tersedia; selain itu membangun URL
// dari field DB_*. url.UserPassword menangani karakter khusus tanpa interpolasi.
func DatabaseURL(envName string, getenv func(string) string) (string, error) {
	if envName == "" {
		envName = "RSBM_DATABASE_URL"
	}
	if dsn := getenv(envName); dsn != "" {
		return dsn, nil
	}
	host, name, user, password := getenv("DB_HOST"), getenv("DB_DATABASE"), getenv("DB_USERNAME"), getenv("DB_PASSWORD")
	if user == "" {
		user = getenv("DB_USER")
	}
	if host == "" || name == "" || user == "" || password == "" {
		return "", errors.New("isi DB_HOST, DB_DATABASE, DB_USERNAME dan DB_PASSWORD atau DSN ENV yang dikonfigurasi")
	}
	port := getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", errors.New("DB_PORT tidak valid")
	}
	ssl := getenv("DB_SSLMODE")
	if ssl == "" {
		ssl = "verify-full"
	}
	switch ssl {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return "", errors.New("DB_SSLMODE tidak valid")
	}
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(host, port), User: url.UserPassword(user, password), Path: "/" + name}
	q := url.Values{"sslmode": {ssl}}
	if cert := getenv("DB_SSLROOTCERT"); cert != "" {
		q.Set("sslrootcert", cert)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
