// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Tes integrasi PostgreSQL pada database fixture khusus, bukan data RS.
package service

import (
	"context"
	_ "embed"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

//go:embed testdata/schema.sql
var fixtureSQL string

func TestPostgresAggregates(t *testing.T) {
	dsn := os.Getenv("RSBM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("RSBM_TEST_DATABASE_URL belum diisi; tes DB fixture tidak dijalankan")
	}
	cfg, e := pgx.ParseConfig(dsn)
	if e != nil {
		t.Fatal("invalid fixture config")
	}
	if !strings.HasPrefix(cfg.Database, "rsbm_api_fixture") {
		t.Fatal("hanya database bernama rsbm_api_fixture* yang diizinkan")
	}
	admin := stdlib.OpenDB(*cfg)
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	schema := fmt.Sprintf("fixture_%d", time.Now().UnixNano())
	if _, e = admin.ExecContext(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	defer admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
	cfg.RuntimeParams["search_path"] = schema
	setup := stdlib.OpenDB(*cfg)
	defer setup.Close()
	if _, e = setup.ExecContext(ctx, fixtureSQL); e != nil {
		t.Fatal(e)
	}
	fixtureURL, e := url.Parse(dsn)
	if e != nil {
		t.Fatal("fixture DSN must be URL")
	}
	params := fixtureURL.Query()
	params.Set("search_path", schema)
	fixtureURL.RawQuery = params.Encode()
	repo, e := OpenPostgres(fixtureURL.String())
	if e != nil {
		t.Fatal(e)
	}
	defer repo.Close()
	client := Client{ID: "fixture", ProfileID: 1, OutpatientDepartments: []int64{10}, InpatientDepartments: []int64{20}, VisitorDepartments: []int64{10, 20, 30}}
	p, e := ParsePeriod(url.Values{"start_date": {"2026-12-20"}, "end_date": {"2026-12-22"}}, time.Now(), false, 3660, 400)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range chartNames {
		t.Run(name, func(t *testing.T) {
			d, e := repo.Chart(ctx, name, client, p)
			if e != nil {
				t.Fatal(e)
			}
			if len(d.Series) == 0 {
				t.Fatal("empty series")
			}
			if strings.Contains(fmt.Sprint(d), "OTHER_TENANT") {
				t.Fatal("tenant leak")
			}
			switch name {
			case "tren-ranap":
				if fmt.Sprint(d.Series[0].Data) != "[2 0 1]" || fmt.Sprint(d.Series[1].Data) != "[0 1 0]" || fmt.Sprint(d.Series[2].Data) != "[3 2 3]" {
					t.Fatal(d)
				}
			case "tren-rajal":
				if fmt.Sprint(d.Series[0].Data) != "[2 1 0]" || fmt.Sprint(d.Series[1].Data) != "[1 0 0]" || fmt.Sprint(d.Series[2].Data) != "[0 1 0]" || fmt.Sprint(d.Series[3].Data) != "[1 0 0]" {
					t.Fatal(d)
				}
			case "ranap-jenis-pasien":
				if sum(d.Series[0].Data) != 3 {
					t.Fatal(d)
				}
			case "rs-jenis-pasien":
				if sum(d.Series[0].Data) != 5 {
					t.Fatal(d)
				}
			case "top-diagnosis":
				if sum(d.Series[0].Data) != 2 {
					t.Fatal(d)
				}
			case "tempat-tidur":
				if sum(d.Series[0].Data) != 1 || sum(d.Series[1].Data) != 1 {
					t.Fatal(d)
				}
			}
		})
	}
	p, _ = ParsePeriod(url.Values{"date": {"2026-12-24"}}, time.Now(), false, 3660, 400)
	d, e := repo.Chart(ctx, "tren-ranap", client, p)
	if e != nil || fmt.Sprint(d.Series[2].Data) != "[2]" {
		t.Fatal("saldo tanpa pergerakan", d, e)
	}
	d, e = repo.Chart(ctx, "rs-jenis-pasien", client, p)
	if e != nil || sum(d.Series[0].Data) != 0 {
		t.Fatal("empty period", d, e)
	}
	if _, e = repo.db.ExecContext(ctx, "INSERT INTO pasiendaftar_t (norec) VALUES ('forbidden')"); e == nil {
		t.Fatal("read-only write accepted")
	}
	var result string
	if e = repo.db.QueryRowContext(ctx, "SHOW default_transaction_read_only").Scan(&result); e != nil || result != "on" {
		t.Fatal("not read-only", e)
	}
}
func sum(v any) int64 {
	var n int64
	for _, a := range v.([]int64) {
		n += a
	}
	return n
}
