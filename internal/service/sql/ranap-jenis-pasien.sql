-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Populasi ranap sama dengan seri Masuk, tidak membuang penjamin null.
SELECT COALESCE(NULLIF(TRIM(kps.kelompokpasien),''),'Lainnya / Belum terpetakan') AS label,COUNT(*)::bigint
FROM pasiendaftar_t pd
JOIN ruangan_m ru ON ru.id=pd.objectruanganlastfk AND ru.kdprofile=$1
LEFT JOIN kelompokpasien_m kps ON kps.id=pd.objectkelompokpasienlastfk AND kps.kdprofile=$1
WHERE pd.kdprofile=$1 AND pd.statusenabled=true AND ru.objectdepartemenfk=ANY($4::bigint[])
 AND pd.tglregistrasi >= $2::timestamp AND pd.tglregistrasi < $3::timestamp
GROUP BY label ORDER BY label
