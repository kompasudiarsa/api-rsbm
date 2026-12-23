// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Periode WITA tervalidasi dan bucket tren tanpa mengabaikan input.
package service

import (
	"errors"
	"net/url"
	"strings"
	"time"
	_ "time/tzdata"
)

var WITA = func() *time.Location {
	l, e := time.LoadLocation("Asia/Makassar")
	if e != nil {
		panic(e)
	}
	return l
}()
var ErrPeriod = errors.New("periode/filter tidak valid, ambigu, atau melampaui batas")

func ParsePeriod(q url.Values, now time.Time, realtime bool, maxDays, maxBuckets int) (Period, error) {
	p := Period{Grain: "day"}
	found := false
	allowed := map[string]bool{"date": true, "start_date": true, "end_date": true, "month": true, "start_month": true, "end_month": true, "year": true, "start_year": true, "end_year": true}
	for key, values := range q {
		if !allowed[key] || len(values) != 1 || strings.TrimSpace(values[0]) == "" {
			return p, ErrPeriod
		}
	}
	if realtime {
		if len(q) > 0 {
			return p, ErrPeriod
		}
		return p, nil
	}
	for _, mode := range []struct{ single, start, end, layout, grain string }{{"date", "start_date", "end_date", "2006-01-02", "day"}, {"month", "start_month", "end_month", "2006-01", "month"}, {"year", "start_year", "end_year", "2006", "year"}} {
		a, b := q.Get(mode.start), q.Get(mode.end)
		single := q.Get(mode.single)
		if a == "" && b == "" && single == "" {
			continue
		}
		if found || (single != "" && (a != "" || b != "")) {
			return p, ErrPeriod
		}
		found = true
		if single != "" {
			a, b = single, single
		}
		if a == "" || b == "" {
			return p, ErrPeriod
		}
		var err error
		p.Start, err = time.ParseInLocation(mode.layout, a, WITA)
		if err != nil {
			return p, ErrPeriod
		}
		p.End, err = time.ParseInLocation(mode.layout, b, WITA)
		if err != nil {
			return p, ErrPeriod
		}
		if p.Start.Year() < 1900 || p.End.Year() > 9998 || p.Start.Format(mode.layout) != a || p.End.Format(mode.layout) != b || p.End.Before(p.Start) {
			return p, ErrPeriod
		}
		p.Grain = mode.grain
		p.End = next(p.End, p.Grain)
	}
	if !found {
		n := now.In(WITA)
		p.Start = time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, WITA)
		p.End = p.Start.AddDate(0, 0, 1)
	}
	if p.End.Sub(p.Start) > time.Duration(maxDays)*24*time.Hour || len(p.Categories()) > maxBuckets {
		return p, ErrPeriod
	}
	return p, nil
}

func next(t time.Time, grain string) time.Time {
	switch grain {
	case "month":
		return t.AddDate(0, 1, 0)
	case "year":
		return t.AddDate(1, 0, 0)
	default:
		return t.AddDate(0, 0, 1)
	}
}
func (p Period) Key(t time.Time) string {
	switch p.Grain {
	case "month":
		return t.In(WITA).Format("2006-01")
	case "year":
		return t.In(WITA).Format("2006")
	default:
		return t.In(WITA).Format("2006-01-02")
	}
}
func (p Period) Categories() []string {
	out := []string{}
	for t := p.Start; t.Before(p.End); t = next(t, p.Grain) {
		out = append(out, p.Key(t))
	}
	return out
}

type Daily struct {
	Day        string
	A, B, C, D int64
}

// Untuk ranap C pada baris Day kosong adalah saldo awal; saldo akhir periode tidak dijumlahkan.
func trend(p Period, rows []Daily, inpatient bool) (Data, error) {
	cats := p.Categories()
	index := map[string]int{}
	for i, k := range cats {
		index[k] = i
	}
	count := 4
	labels := []string{"Terdaftar", "Diperiksa", "Belum diperiksa", "Batal registrasi"}
	if inpatient {
		count = 3
		labels = []string{"Masuk", "Keluar", "Masih dirawat (akhir hari)"}
	}
	values := make([][]int64, count)
	for i := range values {
		values[i] = make([]int64, len(cats))
	}
	byDay := map[string]Daily{}
	balance := int64(0)
	for _, r := range rows {
		if inpatient && r.Day == "" {
			balance = r.C
			continue
		}
		if _, exists := byDay[r.Day]; exists {
			return Data{}, errors.New("duplicate aggregate date")
		}
		byDay[r.Day] = r
	}
	for t := p.Start; t.Before(p.End); t = t.AddDate(0, 0, 1) {
		i := index[p.Key(t)]
		r := byDay[t.Format("2006-01-02")]
		values[0][i] += r.A
		values[1][i] += r.B
		if inpatient {
			balance += r.A - r.B
			if balance < 0 {
				return Data{}, errors.New("negative inpatient balance")
			}
			values[2][i] = balance
		} else {
			values[2][i] += r.C
			values[3][i] += r.D
		}
	}
	d := Data{Categories: cats, Series: []Series{}}
	for i, label := range labels {
		d.Series = append(d.Series, Series{Label: label, Data: values[i]})
	}
	return d, nil
}
