# Profil SMKS TEXAR Karawang — Acuan Penyesuaian WESMK

**Terakhir diperbarui:** 15 Desember 2026  
**Sumber:** Kemendikdasmen (NPSN 20267937) dan situs resmi sekolah `datatexar.com` / `smktexarkarawang.com` (diakses 15 Des 2026).  
Dokumen ini satu-satunya acuan identitas sekolah untuk project WESMK. Isi yang berubah di sekolah (kepala sekolah, kepala program, jumlah rombel) **harus** diperbarui di sini dulu, baru di kode/data.

---

## 1. Identitas resmi

| Item | Isi |
|---|---|
| Nama resmi | **SMKS TEXAR KARAWANG** (nama tampilan: SMKS Texar Klari Karawang) |
| NPSN | 20267937 |
| NDS/NSS | 344022109104 |
| Status | Swasta (SMK), jenjang Dikmen |
| Penyelenggara | Yayasan AL-Ikhlas 09 (NPYP AD5909) |
| SK Pendirian / Operasional | 421.3/KEP.662.HUK/2009, 30 Desember 2009 |
| Akreditasi | **A (Unggul)**, SK 1346/BAN-SM/SK/2021, 8 Desember 2021 |
| Alamat | Jl. Raya Kosambi RT.06 RW.19, Ds. Duren, Kec. Klari, Kab. Karawang, Jawa Barat 41371 |
| Telepon/Faks | 0267 8617 614 |
| Email | smktexarkarawang@gmail.com |
| Website | https://www.smktexarkarawang.com |
| Luas tanah | 8.002 m² |
| Koordinat | -6.370208, 107.370024 |
| Waktu penyelenggaraan | Double shift / 6 hari (data agregator; belum terverifikasi dari sumber resmi sekolah) |
| Pembina sekolah | Drs. H. Suardi, MM; Hj Yoyoh Maesaroh, M.Pd |
| Kepala sekolah | Drs. Nurhayat Arif, M.T |

Operator Dapodik di Kemendikdasmen: Sugeng Sutarto, SE — nama orang, **jangan** dipakai sebagai identitas tampilan publik tanpa izin.

## 2. Visi, Misi, Tujuan (situs resmi)

**Visi:** Berkarakter, berprestasi, dan terampil, serta siap bersaing di Era Revolusi Industri 4.0.

**Misi:**
- Mewujudkan karakter yang unggul, cerdas, dengan IMTAQ dan berprestasi dalam IPTEK.
- Peduli terhadap lingkungan hidup.
- Menyiapkan tamatan yang kompeten di bidangnya dengan cara berlatih sesuai perkembangan teknologi.
- Menjalin kerja sama dengan IDUKA dan alumni dalam pengembangan sinkronisasi kurikulum, Prakerin/PKL, budaya industri, kelas industri, dan pemasaran tamatan.
- Menjalin kerja sama dengan PTN/PTS dalam pengembangan SDM yang unggul.
- Melaksanakan pendidikan karakter wirausaha yang relevan dengan kebutuhan IDUKA dan masyarakat.
- Meningkatkan mutu sekolah.

**Tujuan:** membekali lulusan agar berkarakter dan profesional, peduli lingkungan, kompeten dan mandiri untuk pasar kerja lokal/nasional/internasional, berjiwa wirausaha, terampil dan kreatif.

## 3. Konsentrasi keahlian (5) — nama & kode untuk WESMK

Urutan mengikuti situs resmi. Kode adalah usulan penyesuaian project; **nama tampil harus persis seperti ini**:

| Kode (usul) | Konsentrasi keahlian | Bidang | Kepala program (situs resmi, 2026) |
|---|---|---|---|
| TKRO | Teknik Kendaraan Ringan Otomotif | Teknik Otomotif | Hanny Al Fatih, S.Pd |
| TBO | Teknik Bodi Otomotif | Teknik Otomotif | Wida Rusmayasari, S.Pd |
| RPL | Rekayasa Perangkat Lunak | Teknik Komputer dan Informatika | Cece Heryadi, S.Kom |
| TMI | Teknik Mekanik Industri | Teknik Mesin | Saepul Anwar, S.T |
| TM | Mekatronika | Teknik Elektronika | Lutfi Akbar Pratama, S.Pd |

Catatan: situs resmi juga menulis kode lama "TM" untuk Mekatronika. Jangan pakai TKJ, TBSM, atau AKL — itu sekolah fiksi lama di `scripts/preview/`, bukan Texar.

## 4. Fasilitas (situs resmi)

- Pembelajaran: Lab. Komputer, Lab. Perakitan, Lab. AutoCAD, Lab. Bahasa Inggris, Lab. Mekatronika, Bengkel Teknik Kendaraan Ringan, Bengkel Teknik Mesin, Bengkel Teknik Bodi Otomotif.
- Pendukung: Musholla, Perpustakaan, Koperasi Siswa, lapangan olahraga dan aula, hotspot area, poliklinik, kantin.

## 5. Kesiswaan & layanan yang sudah ada di sekolah

- Ekstrakurikuler: OSIS, Paskibra, Pramuka, PMP, Olahraga.
- Prestasi: lomba olahraga, LKS, IT, kompetensi.
- Alumni: data dan penelusuran alumni.
- Pembelajaran: E-Learning Texar & IT Assalam (`texaslearning.org`), Aplikasi Siswa (`smktexar.com`), Aplikasi Guru (`datatexar.com`), e-Raport dan Dapodik (tautan internal sekolah).
- **BKK**: situs sendiri `bkksmktexarkarawang.com` — WESMK memakai modul BKK/PKL yang sudah ada; jangan buat sistem perekrutan kedua.
- Media sosial resmi: Instagram/TikTok/YouTube `@smktexarkrw`, Linktree `linktr.ee/smktexarkrw`.
- PPDB pernah di `ppdbsmktexar.com` (2024–2025); belum ada bukti PPDB 2026/2027 di situs resmi saat dokumen ini ditulis.

## 6. Pemetaan ke WESMK sekarang

| Kebutuhan Texar | Keadaan WESMK | Tindakan |
|---|---|---|
| Nama sekolah di semua layar | `ui.SchoolName()`, env `WESMK_SCHOOL_NAME`, bawaan masih **SMK Negeri 1 Rekayasa** | Ubah bawaan jadi SMKS Texar Karawang; env tetap bisa menimpa untuk preview |
| Kop surat & tanda tangan kepsek | Tabel `school_profiles` (migrasi 020), kosong sampai diisi Admin TU | Migrasi 034 mengisi profil Texar **hanya bila tabel masih kosong**; Admin TU tetap bisa mengubah lewat UI |
| Program keahlian di landing | Dibaca dari tabel `vocational_majors` + teks statis di `home.templ` masih menyebut TKJ/RPL/TKR/AKL | Teks statis diganti 5 konsentrasi Texar; tabel jurusan diisi Admin TU (tidak di-seed paksa) |
| Visi/misi/fasilitas di landing | Landing generik, belum ada visi/misi Texar | Tambah bila diminta; sumber teks dari dokumen ini, bukan karangan |
| Kepala sekolah di landing | `page.Headmaster` dari profil sekolah | Otomatis benar setelah `school_profiles` terisi |
| BKK & PKL | Modul PKL/BKK sudah ada (domain `pkl`/`bkk`) | Pakai yang ada; samakan istilah IDUKA/DUDI seperti misi sekolah |
| Ekstrakurikuler/alumni tracer | Belum ada modul khusus (tracer study ada tabelnya, belum dipakai) | Tunda sampai diminta; jangan buat modul baru tanpa permintaan |

## 7. Yang belum terverifikasi — jangan dikarang

- Jumlah siswa, rombel per jurusan, dan daftar guru lengkap: ada di situs resmi tetapi berubah tiap semester; ambil dari Dapodik/Admin TU, bukan dari dokumen ini.
- Daftar mitra IDUKA/DUDI: landing WESMK membacanya dari data PKL; jangan tulis nama perusahaan tanpa data nyata.
- Biaya SPP dan tarif per jurusan: belum ada di sumber publik; diisi Admin TU/Bendahara lewat master data.
- Logo resmi: badge pentagon biru dari LinkedIn resmi sekolah (100×100, di-upscale), sudut luar dibuat transparan di `logo-emblem.png`; ikon app + favicon diturunkan darinya. File asli resolusi tinggi belum ada di repo — minta master file ke TU bila perlu cetak besar. Landing sudah memakai foto asli Texar (`texar-*.jpg`: gedung dari galeri Dapodik, kegiatan siswa dari kanal YouTube resmi; kartu program keahlian memakai frame video profil resmi `XGq8MYpd30M` yang di-crop portrait — `texar-tkro/tbo/rpl/tmi/mekatronika.jpg`, sumber per file di `internal/ui/assets/images/README.md`); foto fiktif `fiction-*.jpg` hanya tersisa untuk halaman lain. Jangan klaim foto fiktif sebagai Texar.
- Visi/misi di atas adalah teks situs resmi per 15 Des 2026; bila sekolah memperbaruinya, perbarui dokumen ini.

## 8. Aturan pakai dokumen ini

1. Ubah identitas sekolah **di satu tempat**: bawaan ada di `internal/ui/viewmodel.go` (`SchoolName`), kop surat ada di `school_profiles`. Jangan tambah tempat nama sekolah baru.
2. `WESMK_SCHOOL_NAME` hanya untuk preview instance terpisah (`scripts/preview.sh`), bukan untuk sekolah nyata.
3. Nama orang (kepala sekolah/program) hanya tampil bila ada di `school_profiles`/master data, bukan hardcoded di templ.
