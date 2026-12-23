-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Seluruh registrasi RS, termasuk penjamin tidak terpetakan.
SELECT COALESCE(NULLIF(TRIM(kps.kelompokpasien),''),'Lainnya / Belum terpetakan') AS label,COUNT(*)::bigint
FROM pasiendaftar_t pd
LEFT JOIN kelompokpasien_m kps ON kps.id=pd.objectkelompokpasienlastfk AND kps.kdprofile=$1
WHERE pd.kdprofile=$1 AND pd.statusenabled=true
 AND pd.tglregistrasi >= $2::timestamp AND pd.tglregistrasi < $3::timestamp
GROUP BY label ORDER BY label
