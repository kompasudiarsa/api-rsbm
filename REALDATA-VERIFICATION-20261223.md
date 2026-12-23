# Aktivasi PostgreSQL development — 23 Desember 2026

<!-- Jhon | 2026-12-23 09:15 WITA | TAMBAH: Bukti source, mapping master, query nyata dan proses HTTP setelah sesi SSH baru. -->

- Lokasi: PASEK-SYSDEV, C:\laragon\www\rsbm-api. HTTP hanya 127.0.0.1:18089, bukan publik/LAN. Mode aktif postgres, tanpa fallback demo.
- ENV pengguna dipakai lokal tanpa menyalin atau menampilkan rahasianya. Tidak membaca konfigurasi Antrol.
- Source acuan: eis/app/Http/Controllers/MainController.php getPengunjung (3182), getTrendKunjunganPasienRajal (3312), getTrendKunjunganPasienRanap (4253); helper eis/app/Traits/Valet.php settingDataFixed (300). Query indeks freshness unchanged.
- Master settingdatafixed_m profil 1: KdDepartemenRawatJalan=18,3,27; kdDepartemenEIS=18,3,27,16,9; kdDepartemenRanapFix=16,35,17. Dua entri ranap identik; tidak diubah. hemodialysis_room=332 sesuai source.
- Catatan master: idDepRawatInap=16, sedangkan tren legacy memakai kdDepartemenRanapFix. Departemen 17 berlabel Instalasi Pelatihan, 35 SPI; query master ruangan aktif hanya menemukan 19 ruangan untuk departemen16 dan tidak ada ruangan aktif17/35. API mempertahankan daftar tren legacy, bukan mengubah master DB. Kebenaran klasifikasi historis17/35 belum disahkan; jangan menganggap daftar ini master medis tervalidasi.
- Ketujuh query chart berhasil pada database nyata untuk 20–22 Desember2026. Query RJ semula timeout8s; diubah menjadi population materialized + latest APD DISTINCT ON batch dengan urutan deterministik sama, tidak mengubah DB/index.
- Native Windows go test ./... dan go vet ./cmd/... ./internal/... lulus; native build berhasil.
- 16/16 pemeriksaan HTTP lulus setelah launcher SSH berakhir, termasuk 9 endpoint dashboard/chart, readiness, autentikasi dan filter invalid. Header X-RSBM-Data-Mode=postgres. Bytes docs sesuai sumber.
- Proses diperiksa executable path rsbm-api/bin/rsbm-api.exe; SHA256 188A828F29EC580B39D8C39D74343F01B9E48819F9792E5A61280BDB3F2AF98D.
- Backup: backups/realdata-20261223-0905, bin/rsbm-api-before-realdata-20261223.exe, config/local-before-realdata-20261223.json. Source config.go backup memakai akhiran .bak agar tidak masuk go test ./....
- HTTP development postgres diizinkan hanya jika origin dan listener loopback. Non-loopback tetap HTTPS; tes pengaman loopback lulus. TLS DB mengikuti ENV pengguna yang sudah tersedia; tidak diubah saat pekerjaan ini.
- Tidak mengubah APP lama, master DB, firewall, service Windows atau autostart. Repository memakai read-only session/transaction. Ini tidak membuktikan hak akun DB secara permanen read-only.
- Belum UAT SMART Bali, belum rekonsiliasi angka dengan UI EIS yang login, belum membuktikan histori pemindahan ruangan/penjamin. Snapshot tempat tidur bukan data historis. Dokumentasi memuat contoh sintetis walaupun API aktif sekarang postgres.

## UAT Pak Pasek

Gunakan Postman existing, environment development, token lokal yang sama. GET /readyz harus200; GET /api/smart-dashboard/charts/tren-ranap?start_date=2026-12-20&end_date=2026-12-22 harus200, header mode postgres dan panjang categories/series sesuai. Bandingkan periode dan populasi yang sama di EIS; laporkan selisih untuk rekonsiliasi. Jangan bagikan token atau identitas pasien.
