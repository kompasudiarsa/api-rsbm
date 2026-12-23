// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Agregat demo sintetis berperiode; tidak memakai data pasien.
package service

import (
	"context"
	"fmt"
	"time"
)

type Demo struct{}

func (Demo) Ready(context.Context) error { return nil }
func (Demo) Chart(ctx context.Context, name string, c Client, p Period) (Data, error) {
	if err := ctx.Err(); err != nil {
		return Data{}, err
	}
	if name == "tempat-tidur" {
		return Data{Categories: []string{"Kelas I", "Kelas II", "Kelas III"}, Series: []Series{{Label: "Terpakai", Data: []int64{12, 18, 25}}, {Label: "Kosong", Data: []int64{3, 5, 10}}}}, nil
	}
	rj := []Daily{{Day: "2026-12-20", A: 120, B: 110, C: 8, D: 2}, {Day: "2026-12-21", A: 100, B: 90, C: 9, D: 1}}
	ri := []Daily{{Day: "2026-12-19", A: 40}, {Day: "2026-12-20", A: 12, B: 9}, {Day: "2026-12-21", A: 10, B: 11}, {Day: "2026-12-22", A: 8, B: 7}}
	included := func(day string) bool {
		t, _ := time.ParseInLocation("2006-01-02", day, WITA)
		return !t.Before(p.Start) && t.Before(p.End)
	}
	if name == "tren-rajal" {
		return trend(p, rj, false)
	}
	if name == "tren-ranap" {
		opening := int64(0)
		rows := []Daily{}
		for _, r := range ri {
			t, _ := time.ParseInLocation("2006-01-02", r.Day, WITA)
			if t.Before(p.Start) {
				opening += r.A - r.B
			} else if t.Before(p.End) {
				rows = append(rows, r)
			}
		}
		rows = append(rows, Daily{C: opening})
		return trend(p, rows, true)
	}
	counts := map[string]int64{"Rawat Jalan": 0, "Rawat Inap": 0, "IGD": 0}
	for _, r := range rj {
		if included(r.Day) {
			counts["Rawat Jalan"] += r.A - r.D
		}
	}
	for _, r := range ri {
		if included(r.Day) {
			counts["Rawat Inap"] += r.A
		}
	}
	if included("2026-12-20") {
		counts["IGD"] += 5
	}
	if included("2026-12-21") {
		counts["IGD"] += 7
	}
	total := counts["Rawat Jalan"] + counts["Rawat Inap"] + counts["IGD"]
	switch name {
	case "pengunjung":
		return Data{Series: []Series{{Label: "Rawat Jalan", Data: counts["Rawat Jalan"], Unit: "registrasi"}, {Label: "Rawat Inap", Data: counts["Rawat Inap"], Unit: "registrasi"}, {Label: "IGD", Data: counts["IGD"], Unit: "registrasi"}}}, nil
	case "ranap-jenis-pasien", "rs-jenis-pasien":
		labels := []string{"BPJS", "Umum", "Asuransi Lain", "Perusahaan", "Perjanjian", "Lainnya / Belum terpetakan"}
		values := make([]int64, 6)
		if name == "ranap-jenis-pasien" {
			total = counts["Rawat Inap"]
		}
		values[0] = total * 2 / 3
		values[1] = total - values[0]
		title := "Registrasi Rumah Sakit"
		if name == "ranap-jenis-pasien" {
			title = "Registrasi Rawat Inap"
		}
		return Data{Categories: labels, Series: []Series{{Label: title, Data: values}}}, nil
	case "top-diagnosis":
		if total == 0 {
			return Data{Categories: []string{"Tidak ada data"}, Series: []Series{{Label: "Kemunculan diagnosis", Data: []int64{0}}}}, nil
		}
		return Data{Categories: []string{"CONTOH-A — Diagnosis sintetis A", "CONTOH-B — Diagnosis sintetis B"}, Series: []Series{{Label: "Kemunculan diagnosis", Data: []int64{total / 3, total / 5}}}}, nil
	}
	return Data{}, fmt.Errorf("unknown chart %s", name)
}
