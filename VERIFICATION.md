<!-- Jhon | 2026-12-22 22:36 WITA | TAMBAH: Hasil nyata pengujian dan aktivasi development, bukan pengesahan DB RS. -->
# Hasil verifikasi API RSBM v0.3

## PASEK-SYSDEV

- Akses SSH baca-saja memverifikasi `pasek-sysdev\admin` dan hostname `Pasek-Sysdev`.
- Proyek baru: `C:\laragon\www\rsbm-api`. Folder tidak ada sebelumnya. Instruksi AGENTS pada ancestor Windows yang diperiksa tidak ditemukan. Tidak mengubah APP lama.
- Go native Windows tersedia, dilaporkan `go1.27.4 windows/amd64`.
- `go test -v ./...`, `go vet ./...`, dan build native lulus. Tujuh suite unit/kontrak lulus; tes DB native Windows SKIP karena DSN fixture tidak disediakan di PC. Jangan mengartikan SKIP sebagai pengujian DB RS.
- Source awal terbaru dibandingkan dengan manifest SHA-256 sebelum build. Patch berikutnya hanya runner detached dan skrip smoke test; tidak mengubah Go/executable setelah build yang diuji.
- Executable: `C:\laragon\www\rsbm-api\bin\rsbm-api.exe`.
- SHA-256 executable: `BF73FCEB267C881716795B88A93F9E4D38A7450998D3A4D9BCE52BBBD89C3963`.
- Listener aktual: `127.0.0.1:18089`, PID 2276 pada pemeriksaan (PID dapat berubah). Path proses listener cocok dengan executable proyek.
- Start-Process biasa melalui SSH tidak bertahan setelah sesi selesai. Runner -Background diperbaiki menggunakan Win32_Process.Create, melahirkan proses developer mandiri dari job SSH. Bukan instalasi Windows service/scheduled task; tidak otomatis hidup setelah reboot.
- Token demo dibuat secara lokal pada direktori private dengan ACL akun pengembang + SYSTEM. Tidak dimasukkan source, command line, respons API, laporan atau grup.

## Smoke HTTP dari PC

16 pemeriksaan sesuai status yang diharapkan:

- 9 endpoint dokumentasi API: 2 dashboard + 7 chart = HTTP 200.
- `/healthz` dan `/readyz` = 200 dalam mode demo.
- Tanpa Bearer = 401; query `kdprofile` = 400; endpoint `jenis-pelayanan` yang dihapus = 404.
- `/docs` dan `/openapi.json` = 200.
- Respons berlabel `X-RSBM-Data-Mode: demo`. Struktur wrapper/series serta panjang kategori/series diperiksa; dashboard historis memuat 6 chart.
- Bytes HTML melalui HTTP cocok SHA-256 dengan asset yang dikompilasi.
- Microsoft Edge headless pada PC berhasil merender `/docs` ke screenshot desktop 1366×768; gambar telah diperiksa visual. Screenshot lokal PC: `private\docs-desktop.png`. Bukti ini untuk tampilan awal desktop saja, bukan klik/filter SMART atau seluruh breakpoint.

Ulangi memakai `./verify-dev.ps1` dari folder proyek. Skrip membaca token privat tanpa mencetak nilainya.

## PostgreSQL fixture terisolasi

Pada mirror pengujian Jhon, Go 1.25.5 dan PostgreSQL 15.18 dari toolchain terisolasi:

- Database bernama `rsbm_api_fixture`; schema sintetis temporer. Tidak memakai DSN atau data rumah sakit.
- `RSBM_TEST_DATABASE_URL=... go test -count=1 ./...` lulus, termasuk TestPostgresAggregates yang benar-benar dijalankan, bukan SKIP.
- Ketujuh query chart berhasil dieksekusi pada fixture.
- Ranap 20–22 Desember: masuk `[2,0,1]`, keluar `[0,1,0]`, saldo `[3,2,3]` dari saldo awal 1.
- Tanpa pergerakan pada 24 Desember: saldo tetap 2. Kategori penjamin tak terpetakan tetap terhitung. Total jenis pasien RI = 3 masuk; RS seluruh instalasi = 5 registrasi aktif.
- Registrasi detik akhir hari tercakup; status RJ diperiksa/belum/batal dan APD terakhir deterministik sesuai ekspektasi.
- ID master sama antar-tenant sengaja dibuat untuk menguji join; tidak terjadi keluaran tenant lain.
- Percobaan INSERT melalui koneksi repository ditolak; default_transaction_read_only terbukti on.
- Kegagalan harness awal akibat search_path DSN fixture diperbaiki; gate akhir memakai URL DSN dengan search_path eksplisit dan lulus.
- Instance PostgreSQL fixture dihentikan sesudah pengujian; schema tes dibersihkan oleh harness.

## Yang belum dilakukan

Belum ada koneksi/schema verification/rekonsiliasi DB RS, akun read-only nyata, HTTPS reverse proxy, akses LAN, pendaftaran CMS, maupun UAT SMART live. SQL mengikuti source statis dengan asumsi field/master/tenant dan timezone yang dijelaskan README. Pengembangan dan demo berjalan pada PC PASEK-SYSDEV; fixture SQL di mirror adalah bukti tambahan, bukan pengganti uji DB nyata.

Pencarian memori Jhon pada pekerjaan ini masih tidak tersedia karena ketidakcocokan model indeks. Acuan yang dipakai adalah dokumentasi tersimpan, source dan pemeriksaan tool aktual; diagnosis indeks tersedia melalui `openclaw memory status --index --agent main`.
