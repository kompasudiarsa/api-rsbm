// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Repository PostgreSQL hanya SELECT dan transaksi read-only.
package service

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed sql/*.sql
var queries embed.FS

type Postgres struct{ db *sql.DB }

func OpenPostgres(dsn string) (*Postgres, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("konfigurasi PostgreSQL tidak valid")
	}
	cfg.RuntimeParams["timezone"] = "Asia/Makassar"
	cfg.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.RuntimeParams["statement_timeout"] = "8000"
	cfg.RuntimeParams["application_name"] = "rsbm-smart-api"
	cfg.ConnectTimeout = 5 * time.Second
	db := stdlib.OpenDB(*cfg)
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	return &Postgres{db}, nil
}
func (p *Postgres) Close() error                    { return p.db.Close() }
func (p *Postgres) Ready(ctx context.Context) error { return p.db.PingContext(ctx) }
func intArray(ids []int64) string {
	v := make([]string, len(ids))
	for i, id := range ids {
		v[i] = fmt.Sprint(id)
	}
	return "{" + strings.Join(v, ",") + "}"
}

func (p *Postgres) Chart(ctx context.Context, name string, c Client, period Period) (Data, error) {
	body, err := queries.ReadFile("sql/" + name + ".sql")
	if err != nil {
		return Data{}, errors.New("unknown chart")
	}
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return Data{}, err
	}
	defer tx.Rollback()
	args := []any{c.ProfileID}
	if name != "tempat-tidur" {
		args = append(args, period.Start.Format("2006-01-02 15:04:05"), period.End.Format("2006-01-02 15:04:05"))
	}
	switch name {
	case "pengunjung":
		args = append(args, intArray(c.VisitorDepartments), c.HemodialysisRoom)
	case "tren-rajal":
		args = append(args, intArray(c.OutpatientDepartments))
	case "tren-ranap", "ranap-jenis-pasien":
		args = append(args, intArray(c.InpatientDepartments))
	}
	rows, err := tx.QueryContext(ctx, string(body), args...)
	if err != nil {
		return Data{}, err
	}
	d := Data{Categories: []string{}, Series: []Series{}}
	daily := []Daily{}
	a, b := []int64{}, []int64{}
	for rows.Next() {
		if name == "tren-rajal" || name == "tren-ranap" {
			var v Daily
			if name == "tren-rajal" {
				err = rows.Scan(&v.Day, &v.A, &v.B, &v.C, &v.D)
			} else {
				err = rows.Scan(&v.Day, &v.A, &v.B, &v.C)
			}
			daily = append(daily, v)
		} else {
			var label string
			var x, y int64
			if name == "tempat-tidur" {
				err = rows.Scan(&label, &x, &y)
			} else {
				err = rows.Scan(&label, &x)
			}
			if name == "pengunjung" {
				d.Series = append(d.Series, Series{Label: label, Data: x, Unit: "registrasi"})
			} else {
				d.Categories = append(d.Categories, label)
				a = append(a, x)
				b = append(b, y)
			}
		}
		if err != nil {
			rows.Close()
			return Data{}, err
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return Data{}, err
	}
	if err = tx.Commit(); err != nil {
		return Data{}, err
	}
	if name == "tren-rajal" || name == "tren-ranap" {
		return trend(period, daily, name == "tren-ranap")
	}
	if name == "pengunjung" {
		if len(d.Series) == 0 {
			d.Series = []Series{{Label: "Registrasi", Data: int64(0), Unit: "registrasi"}}
		}
		return d, nil
	}
	if len(a) == 0 {
		d.Categories = []string{"Tidak ada data"}
		a = []int64{0}
		b = []int64{0}
	}
	label := "Kemunculan diagnosis"
	switch name {
	case "rs-jenis-pasien":
		label = "Registrasi Rumah Sakit"
	case "ranap-jenis-pasien":
		label = "Registrasi Rawat Inap"
	case "tempat-tidur":
		d.Series = []Series{{Label: "Terpakai", Data: a}, {Label: "Kosong", Data: b}}
		return d, nil
	}
	d.Series = []Series{{Label: label, Data: a}}
	return d, nil
}
