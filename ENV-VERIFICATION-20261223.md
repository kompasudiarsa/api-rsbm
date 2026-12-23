<!-- Jhon | 2026-12-23 08:38 WITA | TAMBAH: Verifikasi perubahan loader dotenv database. -->
# ENV database — hasil pengujian

- Patch source dibandingkan dengan baseline sebelum edit pada PC; tidak ada perubahan pengguna pada enam file target. Cadangan source dan binary: backups/env-20261223-0838/.
- Loader dotenv v1.5.1 dimuat sebelum config; UTF-8 BOM/CRLF, precedence environment proses, password dengan karakter khusus, validasi port/TLS dan error parser tanpa nilai rahasia diuji.
- Tes unit serta go vet lulus pada mirror dan native Windows. Tes PostgreSQL fixture di PC SKIP karena tidak ada DSN pengujian; tidak mengklaim koneksi database nyata.
- Build baru Windows SHA256: 5A7A8801DA734C322F19B59615170AA5D6C6D90E42CD01258D3B83B2F37D4AB8.
- Penggantian Move-Item dengan tujuan yang masih ada sempat gagal; build lama tetap utuh. Proses lama lalu dihentikan dan ditunggu sampai keluar, executable lama diarsipkan ke bin/rsbm-api-before-env-20261223-0838.exe, kemudian build baru ditempatkan pada nama stabil.
- Hanya rsbm-api development yang direstart, bukan service aplikasi lain. Sesudah sesi SSH peluncur ditutup, 16/16 smoke HTTP lulus dengan binary baru dan mode demo.
- .env aktual dibuat dari template kosong hanya jika belum ada; tidak membaca/mencetak isi atau memasukkan rahasia ke source. ACL file dibatasi akun Windows pengembang dan SYSTEM; template .env.example aman dibagikan.
- .env dan varian privat diabaikan Git; mode dan mapping tenant tetap pada config/local.json. Tidak mengubahnya menjadi postgres, karena parameter database dan mapping nyata belum tersedia.
- Pencarian memori masih tidak tersedia karena ketidakcocokan indeks; seluruh pemeriksaan memakai source dan eksekusi aktual.
