-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Snapshot master bed, tidak mengklaim histori.
SELECT COALESCE(kl.namakelas,'Tanpa kelas') AS label,
 COUNT(*) FILTER(WHERE tt.objectstatusbedfk=1)::bigint,
 COUNT(*) FILTER(WHERE tt.objectstatusbedfk=2)::bigint
FROM tempattidur_m tt
JOIN kamar_m kmr ON kmr.id=tt.objectkamarfk AND kmr.kdprofile=$1 AND kmr.statusenabled=true
JOIN ruangan_m ru ON ru.id=kmr.objectruanganfk AND ru.kdprofile=$1 AND ru.statusenabled=true
LEFT JOIN kelas_m kl ON kl.id=kmr.objectkelasfk AND kl.kdprofile=$1
WHERE tt.kdprofile=$1 AND tt.statusenabled=true GROUP BY label ORDER BY label
