// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Kontrak agregat SMART, tenant dan repository terpisah.
package service

import (
	"context"
	"time"
)

type Series struct {
	Label string `json:"label"`
	Data  any    `json:"data"`
	Unit  string `json:"unit,omitempty"`
}
type Data struct {
	Categories []string `json:"categories,omitempty"`
	Series     []Series `json:"series"`
}
type Envelope struct {
	Data any `json:"data"`
}
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
type Chart struct {
	Type   string `json:"chart_type"`
	Title  string `json:"title"`
	Column string `json:"column"`
	URL    string `json:"api_url"`
}
type Dashboard struct {
	Name    string  `json:"name"`
	Filters []any   `json:"filters"`
	Charts  []Chart `json:"charts"`
}

type Client struct {
	ID                    string   `json:"id"`
	ProfileID             int64    `json:"profile_id"`
	TokenEnv              string   `json:"token_env"`
	PreviousTokenEnv      string   `json:"previous_token_env,omitempty"`
	Scopes                []string `json:"scopes"`
	OutpatientDepartments []int64  `json:"outpatient_departments"`
	InpatientDepartments  []int64  `json:"inpatient_departments"`
	VisitorDepartments    []int64  `json:"visitor_departments"`
	HemodialysisRoom      int64    `json:"hemodialysis_room,omitempty"`
	token                 string
	previousToken         string
}

type Config struct {
	Listen              string   `json:"listen"`
	PublicBaseURL       string   `json:"public_base_url"`
	Mode                string   `json:"mode"`
	DatabaseEnv         string   `json:"database_env"`
	MaxDays             int      `json:"max_days"`
	MaxBuckets          int      `json:"max_buckets"`
	QueryTimeoutSeconds int      `json:"query_timeout_seconds"`
	RequestsPerMinute   int      `json:"requests_per_minute"`
	Clients             []Client `json:"clients"`
}

type Period struct {
	Start, End time.Time
	Grain      string
}
type Repository interface {
	Chart(context.Context, string, Client, Period) (Data, error)
	Ready(context.Context) error
}

var chartNames = []string{"pengunjung", "tren-rajal", "tren-ranap", "ranap-jenis-pasien", "rs-jenis-pasien", "top-diagnosis", "tempat-tidur"}

const prefix = "/api/smart-dashboard/"

func dashboard(base string, realtime bool) Dashboard {
	d := Dashboard{Name: "Executive Report RSBM — Pelayanan", Filters: []any{}, Charts: []Chart{}}
	if realtime {
		d.Name = "Executive Report RSBM — Tempat Tidur Saat Ini"
		d.Charts = append(d.Charts, Chart{"bar-table", "Tempat Tidur Saat Ini per Kelas", "col-md-12", base + prefix + "charts/tempat-tidur"})
		return d
	}
	for _, v := range []struct{ id, kind, title, column string }{
		{"pengunjung", "summary-grid", "Registrasi per Instalasi", "col-md-4"},
		{"tren-rajal", "line", "Tren Registrasi Rawat Jalan", "col-md-12"},
		{"tren-ranap", "line-table", "Tren Rawat Inap — Masuk, Keluar, Masih Dirawat", "col-md-12"},
		{"ranap-jenis-pasien", "bar-table", "Registrasi Rawat Inap Berdasarkan Jenis Pasien", "col-md-6"},
		{"rs-jenis-pasien", "bar-table", "Kunjungan Rumah Sakit Berdasarkan Jenis Pasien", "col-md-6"},
		{"top-diagnosis", "bar-table", "Sepuluh Diagnosis Terbanyak — Kemunculan Diagnosis", "col-md-6"},
	} {
		d.Charts = append(d.Charts, Chart{v.kind, v.title, v.column, base + prefix + "charts/" + v.id})
	}
	return d
}
