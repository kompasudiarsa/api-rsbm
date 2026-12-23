<!-- Jhon | 2026-12-23 08:50 WITA | TAMBAH: Prasyarat trust PostgreSQL berdasarkan kegagalan TLS aktual. -->
# CA PostgreSQL yang dipercaya

Simpan sertifikat CA publik yang diberikan pengelola database sebagai `postgres-ca.crt` pada folder ini. Jangan mengambil sertifikat dari koneksi yang belum diverifikasi lalu mempercayainya otomatis. Jangan menyimpan private key di folder ini.

Sesudah CA tersedia dari sumber tepercaya, isi file `.env` secara lokal:

```dotenv
DB_SSLMODE=verify-full
DB_SSLROOTCERT='C:/laragon/www/rsbm-api/certs/postgres-ca.crt'
```

Gunakan nama host yang cocok dengan sertifikat server. Uji ulang dengan `go run ./cmd/rsbm-check` dari root proyek. Program hanya menampilkan status isian, kategori error, dan mapping yang belum tersedia; tidak mencetak password, token, DSN, atau data pasien.

Mode postgres dan mapping departemen hanya diaktifkan setelah koneksi TLS berhasil serta master profile/departemen disahkan. File CA belum tersedia pada pemeriksaan 23 Desember 2026; jangan membuat sertifikat pengganti atau menonaktifkan verifikasi untuk menyamarkan error.
