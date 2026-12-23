<!-- Jhon | 2026-12-23 08:50 WITA | TAMBAH: Hasil diagnosis aktual, tanpa nilai kredensial. -->
# Diagnosis konfigurasi database

- ENV berhasil dimuat. DB_HOST, DB_PORT, DB_DATABASE, DB_USERNAME, DB_PASSWORD dan DB_SSLMODE terisi; nilainya tidak disalin/ditampilkan.
- RSBM_DATABASE_URL kosong sehingga field DB_* dipakai. DB_SSLROOTCERT kosong.
- Uji PostgreSQL read-only berhenti pada kategori `tls_untrusted_ca`. Username/password belum dapat dinyatakan benar, karena verifikasi TLS gagal sebelum autentikasi selesai.
- Tidak ada kandidat CA pada folder certs proyek, config/certs, atau profil admin .postgresql yang diperiksa. Ini bukan pencarian seluruh PC.
- Config tetap mode demo; daftar outpatient_departments, inpatient_departments dan visitor_departments belum diisi. Profile demo bukan bukti profile DB nyata.
- Ditambahkan cmd/rsbm-check untuk diagnosis yang dapat diulang dan certs/README.md untuk lokasi CA serta contoh pengaturannya. Tidak menimpa ENV yang sudah diisi, tidak mengganti kredensial, tidak mengarang ID master, dan tidak mengubah mode aplikasi.
- Blocker: file CA dari pengelola DB atau lokasi CA terpercaya yang sudah ada perlu diberikan. Setelah TLS berhasil, lanjutkan validasi mapping profile/departemen dari master baca-saja sebelum aktivasi postgres.
- Pencarian memori masih tidak tersedia karena ketidakcocokan model indeks; diagnosis berdasarkan source serta uji aktual di PC PASEK-SYSDEV.
