-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Hitungan kemunculan diagnosis, tanpa join alamat yang dapat menggandakan hitungan.
SELECT dm.kddiagnosa || ' — ' || COALESCE(dm.namadiagnosa,'Tanpa nama') AS label,COUNT(*)::bigint AS jumlah
FROM antrianpasiendiperiksa_t apd
JOIN pasiendaftar_t pd ON pd.norec=apd.noregistrasifk AND pd.kdprofile=$1
JOIN diagnosapasien_t dp ON dp.noregistrasifk=apd.norec AND dp.kdprofile=$1
JOIN detaildiagnosapasien_t ddp ON ddp.objectdiagnosapasienfk=dp.norec AND ddp.kdprofile=$1
JOIN diagnosa_m dm ON dm.id=ddp.objectdiagnosafk AND dm.kdprofile=$1
WHERE apd.kdprofile=$1 AND pd.statusenabled=true
 AND pd.tglregistrasi >= $2::timestamp AND pd.tglregistrasi < $3::timestamp
 AND NULLIF(TRIM(dm.kddiagnosa),'') IS NOT NULL AND dm.kddiagnosa <> '-'
GROUP BY dm.kddiagnosa,dm.namadiagnosa ORDER BY jumlah DESC,label LIMIT 10
