// Jhon | 2026-12-22 22:24 WITA | TAMBAH: Reject malformed query daripada diam-diam mengabaikan filter.
package service

import "net/url"

func parseQuery(raw string) (url.Values, error) { return url.ParseQuery(raw) }
