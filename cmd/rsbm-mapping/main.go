// Jhon | 2026-12-23 09:00 WITA | TAMBAH: Baca hanya setting mapping EIS dan master departemen, tanpa data pasien.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"os"
	"rsbm.local/smart-api/internal/service"
	"time"
)

func main() {
	if service.LoadEnv(".env", true) != nil {
		panic("ENV gagal")
	}
	dsn, e := service.DatabaseURL("RSBM_DATABASE_URL", os.Getenv)
	if e != nil {
		panic("DSN gagal")
	}
	cfg, e := pgx.ParseConfig(dsn)
	if e != nil {
		panic("config gagal")
	}
	cfg.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.RuntimeParams["statement_timeout"] = "8000"
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, e := pgx.ConnectConfig(ctx, cfg)
	if e != nil {
		panic("koneksi gagal")
	}
	defer db.Close(ctx)
	rows, e := db.Query(ctx, `SELECT kdprofile,namafield,nilaifield FROM settingdatafixed_m WHERE lower(namafield) IN ('kddepartemenrawatjalan','kddepartemeneis','kddepartemenranapfix','idde rawatinap','iddeprawatinap') ORDER BY kdprofile,namafield`)
	if e != nil {
		panic("query setting gagal")
	}
	out := []map[string]any{}
	for rows.Next() {
		var p int64
		var n string
		var v *string
		if rows.Scan(&p, &n, &v) != nil {
			panic("scan gagal")
		}
		out = append(out, map[string]any{"profile": p, "key": n, "value": v})
	}
	rows.Close()
	json.NewEncoder(os.Stdout).Encode(out)
	rows, e = db.Query(ctx, `SELECT kdprofile,id,namadepartemen FROM departemen_m WHERE statusenabled=true ORDER BY kdprofile,id`)
	if e != nil {
		panic("query master gagal")
	}
	out = []map[string]any{}
	for rows.Next() {
		var p, id int64
		var n string
		if rows.Scan(&p, &id, &n) != nil {
			panic("scan gagal")
		}
		out = append(out, map[string]any{"profile": p, "id": id, "name": n})
	}
	rows.Close()
	json.NewEncoder(os.Stdout).Encode(out)
	rows, e = db.Query(ctx, `SELECT objectdepartemenfk,COUNT(*) FROM ruangan_m WHERE kdprofile=1 AND objectdepartemenfk IN (16,17,35) AND statusenabled=true GROUP BY objectdepartemenfk`)
 if e != nil { panic("query ruangan gagal") }; counts:=map[int64]int64{};for rows.Next(){var id,n int64;if rows.Scan(&id,&n)!=nil{panic("scan ruangan gagal")};counts[id]=n};rows.Close();json.NewEncoder(os.Stdout).Encode(map[string]any{"active_rooms_by_department":counts})
 repo, e := service.OpenPostgres(dsn)
	if e != nil {
		panic("repository gagal")
	}
	defer repo.Close()
	loc, _ := time.LoadLocation("Asia/Makassar")
	start := time.Date(2026, 12, 20, 0, 0, 0, 0, loc)
	period := service.Period{Start: start, End: start.AddDate(0, 0, 3), Grain: "day"}
	client := service.Client{ProfileID: 1, OutpatientDepartments: []int64{18, 3, 27}, InpatientDepartments: []int64{16, 35, 17}, VisitorDepartments: []int64{18, 3, 27, 16, 9}, HemodialysisRoom: 332}
	for _, name := range []string{"pengunjung", "tren-rajal", "tren-ranap", "ranap-jenis-pasien", "rs-jenis-pasien", "top-diagnosis", "tempat-tidur"} {
		_, err := repo.Chart(ctx, name, client, period)
		r := map[string]any{"chart": name, "ok": err == nil}
		if err != nil {
			var pe *pgconn.PgError
			if errors.As(err, &pe) {
				r["sqlstate"] = pe.Code
				r["message"] = pe.Message
			} else {
				r["error"] = "query_failed"
			}
		}
		json.NewEncoder(os.Stdout).Encode(r)
	}
}
