-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Registrasi menurut ruangan terakhir; perlakuan khusus HD dari setting client.
SELECT CASE WHEN ru.id=$5::bigint THEN 'Instalasi Hemodialisa' ELSE dp.namadepartemen END AS label,
 COUNT(pd.norec)::bigint AS jumlah
FROM departemen_m dp
JOIN ruangan_m ru ON ru.objectdepartemenfk=dp.id AND ru.kdprofile=$1
LEFT JOIN pasiendaftar_t pd ON pd.objectruanganlastfk=ru.id AND pd.kdprofile=$1
 AND pd.statusenabled=true AND pd.tglregistrasi >= $2::timestamp AND pd.tglregistrasi < $3::timestamp
WHERE dp.kdprofile=$1 AND dp.statusenabled=true AND dp.id=ANY($4::bigint[])
GROUP BY label ORDER BY label
