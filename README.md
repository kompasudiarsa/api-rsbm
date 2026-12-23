<!-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Panduan API RSBM development pada PC PASEK-SYSDEV. -->
# API RSBM — SMART Bali v0.3

Proyek Go terpisah dari APP lama. Target pengembangan: **PC PASEK-SYSDEV, `C:\laragon\www\rsbm-api`**. Salinan workspace Jhon hanya mirror kerja/artefak. Tidak memasang Windows service, firewall, reverse proxy atau mengubah aplikasi lain.

## Menjalankan development

Di PowerShell pada folder proyek:

```powershell
.\build.ps1
.\start-dev.ps1
```

Runner demo menggunakan `127.0.0.1:18089`. Port 8088 tidak digunakan karena sudah dipakai proses lain. Untuk proses development latar belakang: `./start-dev.ps1 -Background`. Runner tidak menghentikan listener yang sudah ada. Token demo dibuat otomatis pada `private\dev-token.txt`, ACL hanya akun saat ini dan SYSTEM; nilainya tidak dicetak atau dimasukkan ke source. Jangan kirim token ke grup. Runner membaca token ke environment child process dan membersihkannya dari sesi runner setelah proses dimulai.

<!-- Jhon | 2026-12-22 22:36 WITA | TAMBAH: Runner mandiri untuk umur proses lintas sesi SSH Windows. -->
Mode Background menggunakan WMI Win32_Process.Create untuk melepaskan proses developer dari job SSH. Tidak memasang service/scheduled task dan tidak otomatis hidup setelah reboot. Ulangi pemeriksaan melalui `./verify-dev.ps1`; tidak perlu menyalakan ulang bila listener proyek masih aktif.

- Dokumentasi: `http://127.0.0.1:18089/docs` (HTML kontrak v0.3, contoh sintetis).
- OpenAPI: `http://127.0.0.1:18089/openapi.json`.
- Liveness publik: `/healthz` (bukan bukti DB siap).
- Readiness: `/readyz` memakai Bearer; PostgreSQL melakukan ping, bukan rekonsiliasi source/schema.
- API wajib header `Authorization: Bearer <token>`, `Accept: application/json`.

Contoh request privat di PowerShell, tanpa menampilkan token:

```powershell
$headers = @{ Authorization = 'Bearer ' + (Get-Content .\private\dev-token.txt -Raw).Trim() }
Invoke-RestMethod 'http://127.0.0.1:18089/api/smart-dashboard/charts/tren-ranap?start_date=2026-12-20&end_date=2026-12-22' -Headers $headers | ConvertTo-Json -Depth 8
```

## Endpoint implementasi

Semua GET. Prefix `/api/smart-dashboard/`.

| Path | Isi | Scope |
|---|---|---|
| `dashboards/pelayanan` | 6 chart historis yang diizinkan untuk client | `dashboard:read` |
| `dashboards/tempat-tidur` | Chart snapshot bed | `dashboard:read` |
| `charts/pengunjung` | Kartu registrasi per instalasi | `chart:pengunjung` |
| `charts/tren-rajal` | Terdaftar/diperiksa/belum diperiksa/batal per periode | `chart:tren-rajal` |
| `charts/tren-ranap` | Masuk/keluar/saldo akhir periode | `chart:tren-ranap` |
| `charts/ranap-jenis-pasien` | Registrasi RI per penjamin | `chart:ranap-jenis-pasien` |
| `charts/rs-jenis-pasien` | Registrasi seluruh RS per penjamin | `chart:rs-jenis-pasien` |
| `charts/top-diagnosis` | 10 kemunculan diagnosis terbesar | `chart:top-diagnosis` |
| `charts/tempat-tidur` | Terpakai/kosong per kelas saat ini | `chart:tempat-tidur` |

Tidak ada endpoint reguler/eksekutif, BOR/pendapatan, atau detail pasien. Dashboard berisi URL absolut dari `public_base_url` konfigurasi tepercaya, bukan dari header Host/Forwarded. Chart tanpa scope client tidak ditampilkan dalam dashboard.

## Periode dan status

- `date=YYYY-MM-DD` atau pasangan `start_date,end_date`: bucket harian.
- `month=YYYY-MM` atau `start_month,end_month`: bucket bulanan.
- `year=YYYY` atau `start_year,end_year`: bucket tahunan.
- Tanpa parameter historis: hari ini WITA. Input realtime tidak boleh memuat periode.
- Jangan mencampur mode/pasangan tidak lengkap atau mengirim parameter duplikat. Query tidak dikenal, termasuk `kdprofile`/`token`, ditolak agar tidak diam-diam mengabaikan filter atau mengganti tenant. Filter tambahan belum termasuk kontrak v0.3.
- Batas default 3.660 hari, 400 bucket. Konfigurasi dapat memperkecil/memperbesar dalam batas tervalidasi.
- Awal inklusif, akhir eksklusif pada awal hari berikutnya. Angka pergerakan dijumlah untuk bucket bulan/tahun; saldo ranap memakai nilai akhir bucket, bukan jumlah saldo harian.
- Respons sukses SMART `{ "data": ... }`; error HTTP sesuai dengan body `{ "code": ..., "message": ... }`. Status 400/401/403/404/405/429/503 dibedakan.
- Rate limit default per client 120/menit. Log hanya client, nama chart dan durasi; tidak mencatat token, query, DSN atau data pasien.
- `X-RSBM-Data-Mode: demo` menandai contoh. Mode demo memakai agregat sintetis Desember 2026 dan snapshot bed sintetis, **tidak pernah** fallback saat PostgreSQL gagal. Angka demo dapat berbeda dari contoh ilustratif HTML, tetapi mengikuti periode dan saldo yang konsisten.

## Sumber PostgreSQL

<!-- Jhon | 2026-12-23 08:38 WITA | TAMBAH: Koneksi database dari file .env proyek. -->
### File ENV database

Executable otomatis membaca `.env` pada working directory sebelum memuat config. Pada PC development lokasinya **`C:\laragon\www\rsbm-api\.env`**. Template `.env.example` tidak berisi rahasia. File `.env` aktual harus tetap privat dan tidak di-commit/dibagikan. Runner selalu menetapkan working directory ke folder proyek.

```dotenv
DB_HOST=ISI_HOST_DATABASE
DB_PORT=5432
DB_DATABASE=ISI_NAMA_DATABASE
DB_USERNAME=ISI_USER_READONLY
DB_PASSWORD=''
DB_SSLMODE=verify-full
DB_SSLROOTCERT=
RSBM_DATABASE_URL=
```

Isi password sebenarnya pada file lokal, gunakan kutip tunggal untuk karakter `$`, `#`, spasi dan tanda khusus. `DB_USER` didukung sebagai alias jika `DB_USERNAME` kosong. Port default 5432, TLS default verify-full; isi CA pada DB_SSLROOTCERT bila dibutuhkan. URL dibentuk otomatis dengan escaping username/password.

Urutan sumber: environment proses yang sudah ada **tidak ditimpa** oleh `.env`; DSN penuh dari `database_env` (default RSBM_DATABASE_URL) yang tidak kosong mengambil prioritas atas DB_*. Jangan mengisi dua cara sekaligus. Flag `-env "path\file.env"` memilih file lain; file khusus yang tidak ada atau `.env` rusak menyebabkan startup gagal dengan pesan aman. Default `.env` yang tidak ada tetap didukung untuk kompatibilitas environment Windows. Windows UTF-8 BOM/CRLF didukung.

**File .env saja tidak mengganti mode:** `config/local.json` tetap menentukan `mode`, profile dan daftar departemen. Selama mode demo, koneksi database tidak dipakai. Setelah field nyata dan mapping disahkan, gunakan mode postgres dan jalankan ulang executable. Token demo tetap memakai `private/dev-token.txt`; tidak disalin ke template ENV. Perubahan ENV dibaca saat restart, bukan hot reload.

1. Salin `config/postgres.example.json` ke `config/local.json` lalu isi ID profile dan daftar departemen RJ/RI/pengunjung berdasarkan master RS. `hemodialysis_room` opsional untuk pemisahan khusus HD; jangan menganggap ID 332 berlaku pada semua RS.
2. Isi field DB_* dalam `.env` untuk **akun SELECT-only khusus**, atau tetapkan DSN penuh `RSBM_DATABASE_URL`. Sediakan `RSBM_SMART_TOKEN` (minimal 32 karakter, tanpa whitespace) ketika menjalankan executable langsung. DSN tidak ditulis dalam JSON/source. Token sebelumnya dapat disediakan pada `RSBM_SMART_TOKEN_PREVIOUS` saat rotasi, lalu dihapus saat masa transisi selesai.
3. Tetapkan origin HTTPS nyata pada `public_base_url`. Jalankan executable langsung dengan `-config config/local.json`; runner start-dev sengaja hanya untuk demo.
4. SQL berada di `internal/service/sql/`, selalu parameterized. Koneksi menyetel `default_transaction_read_only=on`, zona WITA, statement timeout 8 detik; setiap chart memakai transaksi read-only repeatable-read. Gunakan TLS PostgreSQL sesuai jaringan/CA tepercaya; jangan menonaktifkan verifikasi untuk produksi.
5. Asumsi SQL: schema `search_path` yang benar pada akun DB, field source legacy tersedia, dan waktu tersimpan sebagai timestamp lokal WITA atau timestamptz yang ditampilkan pada session WITA. Jika kolom timestamp tanpa timezone sebenarnya UTC, lakukan penyesuaian adapter sebelum live. Tidak memodifikasi schema atau membuat indeks produksi otomatis.

`profile_id`, scope, daftar departemen dan token terikat client pada server. Parameter request tidak dapat menggantinya. Semua join master dibatasi tenant. Perlu verifikasi schema nyata: bila master tertentu bersifat global/shared, mapping tenant harus disahkan; jangan melepas filter secara global hanya agar query berhasil.

### Keputusan definisi dan selisih terarah dari legacy

- Jenis pasien = penjamin **terakhir**. Registrasi bukan pasien unik/APD; riwayat penjamin saat admisi belum ada.
- Ranap mengikuti tanggal registrasi/pulang dan departemen ruangan terakhir agar sesuai basis EIS. Bukan tanggal admisi bangsal aktual pada pasien pindahan.
- Penjamin null/tidak ditemukan dikelompokkan Lainnya / Belum terpetakan, bukan dibuang oleh inner join.
- RJ memakai APD terakhir dengan urutan deterministik; registrasi aktif tanpa APD masuk belum diperiksa, sementara legacy inner join menghilangkannya. Registrasi statusenabled null dikecualikan. Ini perubahan definisi eksplisit untuk mencegah kehilangan hitungan.
- Diagnosis tidak melakukan join alamat yang tidak digunakan pada chart; menghindari penggandaan karena lebih dari satu alamat. Tetap menghitung kemunculan detail diagnosis, bukan pasien unik/diagnosis utama.
- Pengunjung memisahkan HD bila ID kamar/ruangan khusus dikonfigurasi. Seri ranap dan jenis pasien ranap menggunakan populasi yang sama.
- Snapshot tempat tidur hanya membagi status 1 terpakai/2 kosong sesuai source, status lain tidak dimasukkan. Belum ada histori bed.

## Tes dan build

Go 1.25+; dependency pgx v5 dipin di go.mod/go.sum. Rujukan driver: https://pkg.go.dev/github.com/jackc/pgx/v5/stdlib.

```powershell
go test -v ./...
go vet ./...
go build -trimpath -o bin\rsbm-api.exe .\cmd\rsbm-api
```

Tes PostgreSQL hanya dijalankan bila `RSBM_TEST_DATABASE_URL` menunjuk database sintetis bernama `rsbm_api_fixture*`. Tes membuat/menghapus schema fixture di DB tersebut; **jangan pakai DSN rumah sakit**. Tanpa environment ini, `TestPostgresAggregates` SKIP dan kelulusan unit tidak membuktikan SQL/database.

```powershell
go test -v ./internal/service -run TestPostgresAggregates
```

Sebelum live: rekonsiliasi terhadap EIS pada periode sama, pastikan ID departemen/master dan timezone, uji token/scopes/tenant serta filter SMART lewat origin HTTPS. Aktivasi server, firewall, reverse proxy dan pendaftaran CMS adalah langkah operasional terpisah. Catatan hasil aktual ada di `VERIFICATION.md` setelah tes.
