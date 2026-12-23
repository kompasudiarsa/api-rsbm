-- Jhon | 2026-12-22 22:24 WITA | TAMBAH: Skema minimal sintetis dengan ID master bentrok antar-tenant untuk tes isolasi.
CREATE TABLE departemen_m(id bigint,kdprofile bigint,namadepartemen text,statusenabled boolean);
CREATE TABLE ruangan_m(id bigint,kdprofile bigint,objectdepartemenfk bigint,namaruangan text,statusenabled boolean);
CREATE TABLE kelompokpasien_m(id bigint,kdprofile bigint,kelompokpasien text);
CREATE TABLE pasiendaftar_t(norec text,kdprofile bigint,objectruanganlastfk bigint,objectkelompokpasienlastfk bigint,tglregistrasi timestamp,tglpulang timestamp,statusenabled boolean);
CREATE TABLE antrianpasiendiperiksa_t(norec text,kdprofile bigint,noregistrasifk text,tglmasuk timestamp,ispelayananpasien boolean);
CREATE TABLE diagnosapasien_t(norec text,kdprofile bigint,noregistrasifk text);
CREATE TABLE detaildiagnosapasien_t(kdprofile bigint,objectdiagnosapasienfk text,objectdiagnosafk bigint);
CREATE TABLE diagnosa_m(id bigint,kdprofile bigint,kddiagnosa text,namadiagnosa text);
CREATE TABLE kelas_m(id bigint,kdprofile bigint,namakelas text);
CREATE TABLE kamar_m(id bigint,kdprofile bigint,objectruanganfk bigint,objectkelasfk bigint,statusenabled boolean);
CREATE TABLE tempattidur_m(kdprofile bigint,objectkamarfk bigint,objectstatusbedfk bigint,statusenabled boolean);
INSERT INTO departemen_m VALUES (10,1,'Rawat Jalan',true),(20,1,'Rawat Inap',true),(30,1,'IGD',true),(10,2,'OTHER_TENANT',true),(20,2,'OTHER_TENANT',true);
INSERT INTO ruangan_m VALUES (100,1,10,'RJ',true),(200,1,20,'RI',true),(100,2,10,'OTHER_TENANT',true),(200,2,20,'OTHER_TENANT',true);
INSERT INTO kelompokpasien_m VALUES (1,1,'BPJS'),(2,1,'Umum'),(1,2,'OTHER_TENANT');
INSERT INTO pasiendaftar_t VALUES
 ('opening',1,200,1,'2026-12-19 10:00',null,true),
 ('i1',1,200,1,'2026-12-20 11:00','2026-12-21 08:00',true),
 ('i2',1,200,null,'2026-12-20 23:59:59.999',null,true),
 ('i3',1,200,999,'2026-12-22 00:00','2026-12-23 00:00',true),
 ('closed',1,200,1,'2026-12-18 10:00','2026-12-19 10:00',true),
 ('rj1',1,100,1,'2026-12-20 23:59:59.999',null,true),
 ('rj2',1,100,2,'2026-12-21 10:00',null,true),
 ('cancelled',1,100,1,'2026-12-20 10:00',null,false),
 ('other',2,200,1,'2026-12-20 10:00',null,true);
INSERT INTO antrianpasiendiperiksa_t VALUES ('apd-old',1,'rj1','2026-12-20 22:00',false),('apd-new',1,'rj1','2026-12-20 23:59:59.999',true);
INSERT INTO diagnosapasien_t VALUES ('diagnosis',1,'apd-new');
INSERT INTO detaildiagnosapasien_t VALUES (1,'diagnosis',1),(1,'diagnosis',1);
INSERT INTO diagnosa_m VALUES (1,1,'TEST-A','Diagnosis sintetis'),(1,2,'OTHER_TENANT','OTHER_TENANT');
INSERT INTO kelas_m VALUES (1,1,'Kelas I'),(1,2,'OTHER_TENANT');
INSERT INTO kamar_m VALUES (1,1,200,1,true),(1,2,200,1,true);
INSERT INTO tempattidur_m VALUES (1,1,1,true),(1,1,2,true),(1,1,3,true),(1,1,1,false),(2,1,1,true);
