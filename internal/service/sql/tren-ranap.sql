-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Saldo awal + pergerakan periode yang diminta, termasuk hari tanpa pergerakan di adapter.
WITH base AS MATERIALIZED (
 SELECT pd.tglregistrasi,pd.tglpulang FROM pasiendaftar_t pd
 JOIN ruangan_m ru ON ru.id=pd.objectruanganlastfk AND ru.kdprofile=$1
 WHERE pd.kdprofile=$1 AND pd.statusenabled=true AND ru.objectdepartemenfk=ANY($4::bigint[])
 AND pd.tglregistrasi < $3::timestamp
 AND (pd.tglpulang IS NULL OR pd.tglpulang >= $2::timestamp)
), events AS (
 SELECT tglregistrasi::date AS hari,1::bigint AS masuk,0::bigint AS keluar FROM base WHERE tglregistrasi >= $2::timestamp
 UNION ALL
 SELECT tglpulang::date,0::bigint,1::bigint FROM base WHERE tglpulang >= $2::timestamp AND tglpulang < $3::timestamp
)
SELECT '' AS hari,0::bigint AS masuk,0::bigint AS keluar,COUNT(*)::bigint AS saldo FROM base WHERE tglregistrasi < $2::timestamp
UNION ALL
SELECT to_char(hari,'YYYY-MM-DD'),SUM(masuk)::bigint,SUM(keluar)::bigint,0::bigint FROM events GROUP BY hari
