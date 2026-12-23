-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Agregasi RJ dan status kunjungan terakhir; tidak mengambil identitas pasien.
-- Jhon | 2026-12-23 09:05 WITA | UBAH: Batasi populasi dahulu dan pilih APD terakhir secara batch agar tidak scan berulang per registrasi.
WITH population AS MATERIALIZED (
 SELECT pd.norec,pd.tglregistrasi::date AS hari,pd.statusenabled
 FROM pasiendaftar_t pd
 JOIN ruangan_m ru ON ru.id=pd.objectruanganlastfk AND ru.kdprofile=$1
 WHERE pd.kdprofile=$1 AND ru.objectdepartemenfk=ANY($4::bigint[])
 AND pd.statusenabled IS NOT NULL
 AND pd.tglregistrasi >= $2::timestamp AND pd.tglregistrasi < $3::timestamp
), latest AS (
 SELECT DISTINCT ON (a.noregistrasifk) a.noregistrasifk,a.ispelayananpasien
 FROM antrianpasiendiperiksa_t a JOIN population p ON p.norec=a.noregistrasifk
 WHERE a.kdprofile=$1
 ORDER BY a.noregistrasifk,a.tglmasuk DESC NULLS LAST,a.norec DESC
), x AS (
 SELECT p.hari,p.statusenabled,a.ispelayananpasien
 FROM population p LEFT JOIN latest a ON a.noregistrasifk=p.norec
)
SELECT to_char(hari,'YYYY-MM-DD'),COUNT(*)::bigint,
 COUNT(*) FILTER(WHERE statusenabled=true AND ispelayananpasien=true)::bigint,
 COUNT(*) FILTER(WHERE statusenabled=true AND ispelayananpasien IS NOT true)::bigint,
 COUNT(*) FILTER(WHERE statusenabled=false)::bigint
FROM x GROUP BY hari ORDER BY hari
