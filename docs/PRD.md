# PRD WESMK — Product Requirements Document

**Versi:** 1.0
**Tanggal:** 5 Desember 2026
**Status:** aktif — menggantikan blueprint V3 sebagai acuan keputusan produk
**Basis kode:** `main` @ 5 Des 2026 (±21.500 baris Go, ±5.950 baris templ, 17 migrasi, 75 tabel, 49 file test)
**Input utama:** `rencana sementara.pdf` — *WESMK Mega Super Blueprint V3 Ultimate* (20 halaman)
**Review pendamping:** [`review-2026-12-05.md`](review-2026-12-05.md)

> Cara pakai dokumen ini: bagian 1–7 untuk memutuskan **apa yang dibangun dan untuk siapa**;
> bagian 8–10 untuk **apa yang sudah ada dan apa yang harus diterima**; bagian 11–15 untuk
> **batasan, risiko, dan urutan kerja**. Kalau ada konflik dengan blueprint V3, dokumen ini
> menang. Kalau ada konflik dengan `AGENTS.md` soal stack/gaya visual, `AGENTS.md` menang.

---

## 1. Ringkasan produk

WESMK adalah **ERP sekolah menengah kejuruan**: satu aplikasi web yang menangani operasional
harian sekolah — kehadiran, nilai dan ujian, SPP, PKL, bimbingan konseling, surat-menyurat,
dan administrasi TU — untuk sembilan peran yang masing-masing hanya melihat menu dan data
yang relevan.

Yang membedakannya dari aplikasi administrasi sekolah biasa bukan jumlah fiturnya, melainkan
**sikap produk**:

1. **Tidak ada ranking 1–40.** Apresiasi diberikan lewat lencana keahlian positif.
2. **Orang tua adalah partner**, bukan pengawas. Dashboard menekankan perkembangan, bukan tuduhan.
3. **Uang, nilai, PIN, OTP, dan kunci jawaban hanya hidup di server.** Browser tidak pernah
   memegang angka yang menentukan.
4. **Satu layar satu tujuan.** Tanpa grafik dekoratif, tanpa metrik palsu.
5. **Data yang tidak bisa dipertanggungjawabkan tidak ditampilkan.** Lebih baik "belum ada data"
   daripada angka karangan.

Poin 5 adalah standar yang paling sering dilanggar di kode saat ini (lihat review) dan menjadi
tema utama rilis berikutnya.

### 1.1 Status jujur hari ini

| Aspek | Status |
|---|---|
| Kelengkapan UI 9 peran | ✅ semua portal punya route dan halaman |
| Auth, sesi, MFA, scoping baca | ✅ berjalan dan teruji |
| Nilai kuis/CBT di server | ✅ kunci jawaban tidak dikirim ke siswa |
| Pembayaran & ledger | 🔶 jalur server siap, provider VA belum disambung |
| Sumber data | 🔶 blob `app_state` masih sumber utama; 5 domain sudah dual-read |
| Integritas data (geofence PKL, peer-report, gatekeeper SPP) | ❌ masih ada nilai karangan / cek yang hanya di UI |
| Operasional (backup, monitoring, worker) | ❌ belum ada |
| Layak menyimpan data siswa/keuangan nyata | ❌ belum — lihat §11 gate pilot |

---

## 2. Masalah yang diselesaikan

Blueprint V3 mendaftar 10 penyakit SMK. Setelah dikelompokkan, ada **lima masalah produk**
yang benar-benar menentukan prioritas:

| # | Masalah | Gejala di lapangan | Modul penanggung jawab |
|---|---|---|---|
| M1 | **Ujian tidak bisa dipercaya** | server sekolah lama tumbang saat 1.000 siswa ujian; siswa membuka F12, pindah tab, bertanya ke grup WA; waktu ujian diatur jam HP | CBT (`FR-CBT-*`) |
| M2 | **Uang sekolah bocor dan menagih dengan cara yang menyakitkan** | tunggakan ratusan juta; buku kas bisa diedit; siswa diusir dari ujian di depan teman | Keuangan (`FR-FIN-*`) |
| M3 | **Administrasi guru menghabiskan waktu mengajar** | absensi manual, jurnal "Bab 2", koreksi esai ratusan lembar, rapor dikejar di akhir semester | Akademik (`FR-AKD-*`) |
| M4 | **Data siswa dan disiplin tidak jujur** | ranking mempermalukan; kesiswaan hanya mencatat poin tanpa membina; bullying tidak dilaporkan | Kesiswaan (`FR-DSC-*`), PKL (`FR-PKL-*`) |
| M5 | **Orang tua tidak tahu apa yang terjadi selama 3 tahun** | kaget biaya PKL/UKK; tidak tahu anaknya sedang kesulitan; tidak tahu arah setelah lulus | Portal ortu (`FR-ORT-*`), BKK |

Fitur yang tidak bisa dipetakan ke salah satu dari lima masalah ini **tidak masuk roadmap**
kecuali diminta eksplisit oleh sekolah.

---

## 3. Tujuan dan non-tujuan

### 3.1 Tujuan (12 bulan)

| ID | Tujuan | Ukuran |
|---|---|---|
| G1 | Satu sekolah bisa menjalankan operasional harian dengan data nyata | 9 peran aktif; ≥80% guru mengisi jurnal per minggu |
| G2 | Ujian CBT tidak bisa dicurangi lewat jalur klien | 0 endpoint ujian yang menerima waktu/kunci/status dari browser |
| G3 | Setiap rupiah tercatat dan bisa direkonsiliasi | total ledger = total gateway + kas, selisih 0 |
| G4 | Orang tua terlibat, bukan hanya menagih | ≥60% akun wali membuka portal minimal 2×/bulan |
| G5 | Tidak ada data karangan di produksi | 0 record yang dibuat tanpa input nyata (geofence, cluster, dsb.) |

### 3.2 Non-tujuan (tegas)

- **Bukan pengganti Dapodik atau e-Rapor Kemdikbud.** WESMK menyiapkan ekspor sesuai format,
  bukan menggantikan kewajiban pelaporan resmi.
- **Bukan LMS.** Tidak ada video pembelajaran, forum diskusi, atau marketplace kursus.
- **Bukan website profil sekolah.** Halaman publik dibatasi: landing, login, verifikasi dokumen,
  approval DUDI.
- **Bukan sistem pembayaran.** WESMK mencatat; uang bergerak lewat gateway/VA bank.
- **Bukan aplikasi mobile native.** Mobile-first web; PWA boleh menyusul.
- **Tidak menampilkan ranking, skor publik, atau perbandingan antar siswa.**

---

## 4. Pengguna dan peran

**Keputusan:** tetap **9 peran** seperti kode, bukan 8 seperti blueprint V3. Peran `developer`
dibutuhkan untuk bug report dan audit dan sudah ada di `internal/auth/policy.go`.

| Peran | Kode | Login | Portal | Sub-peran / flag |
|---|---|---|---|---|
| Siswa | `student` | NISN + kata sandi | `/student/{tab}` | ketua kelas, sekretaris, alumni, peserta PKL |
| Orang tua/wali | `parent` | magic link WhatsApp | `/parent/{tab}` | wali dari 1 anak (saat ini) |
| Guru | `teacher` | NIP + kata sandi | `/teacher/{tab}` | guru mapel, pengawas CBT, wali kelas, pembimbing PKL |
| Kesiswaan/BK | `discipline` | kata sandi | `/discipline/{tab}` | — |
| Piket | `piket` | kata sandi | `/piket/{tab}` | — |
| Bendahara | `treasurer` | kata sandi + **MFA** | `/treasurer/{tab}` | — |
| Admin TU | `admin_tu` | kata sandi + **MFA** | `/admin/{tab}` | operator Dapodik |
| Kepala sekolah | `headmaster` | kata sandi + **MFA** | `/headmaster/{tab}` | — |
| Developer | `developer` | kata sandi + **MFA** | `/developer/{tab}` | — |

**Yayasan:** blueprint menyebut "Kepala Sekolah & Yayasan" sebagai satu peran. **Keputusan PRD:**
yayasan tidak menjadi peran baru. Jika dibutuhkan, yayasan memakai akun `headmaster` dengan
lingkup baca saja, atau ditambahkan kemudian sebagai peran `trustee` dengan akses laporan agregat.
Keputusan ini menunggu konfirmasi pemilik sekolah (§16, D-02).

### 4.1 Kebutuhan pengguna per peran

| Peran | Yang paling sering dilakukan | Yang paling penting baginya |
|---|---|---|
| Siswa | cek tagihan, absen, kuis harian, kerjakan ujian, unggah tugas | status SPP jelas, ujian tidak dipotong tanpa alasan, nilainya transparan |
| Orang tua | baca kabar anak, ajukan izin, bayar SPP | tidak ada kejutan biaya, tahu anaknya kesulitan sebelum terlambat |
| Guru | absensi, jurnal, bank soal, koreksi | pekerjaan administratif < 10 menit per kelas |
| Kesiswaan | pelanggaran, peer report, konseling | kasus tidak bisa disembunyikan, tapi siswa juga tidak dihakimi |
| Piket | radar kelas kosong, inval, gerbang | tahu kelas kosong dalam < 5 menit |
| Bendahara | tagihan, kas tunai, dispensasi | tidak ada uang hilang, tidak ada siswa tertahan tanpa jalan keluar |
| Admin TU | master data, berkas, surat, Dapodik | input sekali, dipakai di mana-mana |
| Kepala sekolah | KPI, approval, e-sign | angka yang bisa dipertanggungjawabkan ke yayasan |
| Developer | bug report, audit | bisa mereproduksi masalah tanpa akses data sensitif |

---

## 5. Prinsip produk (tidak bisa ditawar)

| ID | Prinsip | Konsekuensi teknis |
|---|---|---|
| P1 | **Server pemegang kebenaran** | Waktu ujian, skor, saldo, status kunci, PIN, OTP, kunci jawaban tidak pernah berasal dari form/JS |
| P2 | **Jangan mengarang data** | Tidak ada fallback koordinat, cluster, nama perusahaan, atau foto contoh di jalur produksi. Kalau data tidak ada → tampilkan "belum ada" |
| P3 | **Tidak ada hukuman otomatis** | AI, ambang poin, atau peer report tidak pernah menjatuhkan sanksi tanpa keputusan manusia |
| P4 | **Minimisasi data publik** | `/verify` hanya menjawab kode yang dikirim pengunjung; tidak pernah menampilkan daftar |
| P5 | **Satu sumber kebenaran per agregat** | Blob atau tabel, tidak pernah keduanya sebagai sumber permanen |
| P6 | **Aksesibilitas bukan tambahan** | Kontras AA, fokus terlihat, target sentuh 48px, bisa dipakai tanpa mouse |
| P7 | **Bisa dioperasikan** | Kalau tidak bisa di-backup, dimonitor, dan dipulihkan, belum dianggap selesai |

---

## 6. Ruang lingkup rilis

### 6.1 Rilis 1 — Pilot satu sekolah (target: 10–12 minggu)

Hanya yang dibutuhkan agar operasional harian berjalan dengan data nyata:

- Integritas: tutup semua temuan P0/P1 di review (seed demo, geofence PKL, gatekeeper,
  peer-report, OTP, `/verify` DUDI).
- Keuangan: tagihan bulanan, kas tunai, dispensasi, ledger + reversal, **satu** gateway VA.
- CBT: bank soal, timer server, proctoring dasar (polling dulu), penilaian esai oleh guru.
- Akademik: presensi, izin ortu, jurnal, daily quiz, rekap nilai per mapel.
- Master data + akun: siswa, guru, kelas, jadwal, wali, rollover.
- Operasional: backup harian, restore drill, monitoring `/api/health`, job queue minimal.

### 6.2 Rilis 2 — Kedalaman (setelah pilot stabil)

Rapor holistik 360° resmi, badge, Rewind, SSE proctoring, rekonsiliasi otomatis,
object storage, impor/ekspor e-Rapor, surat PDF ber-QR, KPI kepsek dari tabel.

### 6.3 Ditunda / opsional

Dapodik otomatis, PWA offline, AI empathy translation, AI narasi rapor, BKK lanjutan,
multi-anak per akun wali, multi-sekolah (tenant), aplikasi native.

### 6.4 Di luar cakupan permanen

Ranking siswa, leaderboard publik, integrasi jual-beli, chat bebas antar siswa,
penyimpanan video pembelajaran.

---

## 7. Kebutuhan fungsional

Legenda status: ✅ jalan dan teruji · 🔶 sebagian · ⬜ belum ada.
Prioritas: **P0** = wajib sebelum data nyata · **P1** = wajib untuk pilot penuh · **P2** = setelah pilot.

### 7.1 Publik & autentikasi

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-PUB-01 | Landing publik yang menjelaskan produk dan mengarahkan ke login | P1 | ✅ | tampil < 1 dtk, responsif 360–1920px, tanpa data siswa |
| FR-PUB-02 | Login NISN/NIP + kata sandi, rate limit 5 gagal/10 menit per IP+akun | P0 | ✅ | percobaan ke-6 ditolak; pesan error tidak membocorkan akun ada/tidak |
| FR-PUB-03 | MFA TOTP wajib untuk admin_tu, treasurer, headmaster, developer | P0 | ✅ | sesi belum ter-enroll hanya bisa membuka `/security` |
| FR-PUB-04 | Magic link orang tua: sekali pakai, 5 menit, konfirmasi lewat POST | P0 | ✅ | tautan yang sudah dipakai gagal; GET tidak membuat sesi |
| FR-PUB-05 | Verifikasi publik kwitansi/surat lewat HMAC, hanya untuk kode yang dikirim | P0 | 🔶 | tidak ada daftar dokumen; kode salah → "tidak ditemukan" |
| FR-PUB-06 | Approval jurnal PKL oleh DUDI memakai **token per-jurnal**, bukan ID jurnal + PIN bersama | P0 | ⬜ | token 128-bit, sekali pakai, kedaluwarsa; PIN saja tidak cukup |
| FR-PUB-07 | Satu sesi aktif per akun; login baru membatalkan sesi lama | P1 | ✅ | perangkat lama logout otomatis |
| FR-PUB-08 | Halaman `/security`: enrollment TOTP, recovery code, sesi, riwayat login | P1 | ✅ | recovery code sekali pakai |

### 7.2 Identitas & master data

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-IDN-01 | Onboarding siswa membuat profil, akun siswa, akun wali, relasi — satu transaksi | P0 | ✅ | NISN/WA duplikat ditolak; gagal sebagian → rollback |
| FR-IDN-02 | Satu akun wali bisa terhubung ke beberapa anak | P2 | ⬜ | tabel relasi; dashboard memilih anak |
| FR-IDN-03 | Tahun ajaran aktif tunggal, kelas per jurusan, jadwal per kelas | P0 | ✅ | tidak bisa ada dua tahun aktif |
| FR-IDN-04 | Rollover tahun ajaran: pemetaan kelas, kelulusan tingkat 12, audit | P1 | ✅ | satu transaksi; siswa pindah kelas dan tahun aktif berganti |
| FR-IDN-05 | Profil sekolah (nama, alamat, logo, kepsek) + tarif SPP per tahun | P1 | ⬜ | dipakai kop surat, kwitansi, dan tagihan |
| FR-IDN-06 | Impor CSV siswa/guru dengan laporan baris gagal | P2 | ⬜ | baris valid masuk, baris cacat dilaporkan |
| FR-IDN-07 | Ubah peran akun oleh Admin TU + audit | P2 | ⬜ | perubahan langsung berlaku di sesi berikutnya |

### 7.3 Keuangan

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-FIN-01 | Tagihan SPP bulanan otomatis + diskon KIP/beasiswa/yatim | P1 | 🔶 | job tanggal 1 idempoten; tidak menggandakan tagihan |
| FR-FIN-02 | Virtual Account: intent, callback HMAC, idempoten | P0 | 🔶 | callback ganda tidak menambah pembayaran; nominal/status hanya dari callback |
| FR-FIN-03 | Rekonsiliasi harian gateway vs ledger, alert selisih | P1 | ⬜ | selisih > 0 memicu alert + laporan |
| FR-FIN-04 | Kas tunai loket dengan PIN 6 digit + kwitansi bernomor | P0 | ✅ | PIN salah ditolak & dibatasi; kwitansi tidak bisa dihapus |
| FR-FIN-05 | Ledger append-only + reversal ber-OTP kepala sekolah | P0 | 🔶 | tidak ada UPDATE/DELETE (trigger); OTP acak kriptografis, sekali pakai, TTL ≤5 menit |
| FR-FIN-06 | Dispensasi 7 hari bersurat + tiket darurat 1 sesi | P0 | 🔶 | mengubah akses ujian tanpa mengubah status piutang; tercatat + audit |
| FR-FIN-07 | **Gatekeeper SPP di server** saat mulai ujian | P0 | ⬜ | `POST /api/learning/exam/start` menolak bila tagihan wajib belum lunas dan tidak ada dispensasi aktif |
| FR-FIN-08 | Pengingat WA H-3/H-0/H+3/H+7 lewat worker | P2 | ⬜ | status kirim tercatat; gagal → retry |
| FR-FIN-09 | Laporan arus kas, tunggakan, dan rekap per kelas/jurusan | P1 | 🔶 | angka bisa ditelusuri ke ledger |
| FR-FIN-10 | Refund/void terkontrol, tidak pernah menghapus baris | P1 | 🔶 | hanya lewat entri pembalik + approval |

### 7.4 CBT & penilaian ujian

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-CBT-01 | Bank soal: PG, PG kompleks, esai + rubrik; kunci jawaban hanya di server | P0 | ✅ | payload siswa tidak memuat `correctKey`/`essayRubric` |
| FR-CBT-02 | Sesi ujian dengan deadline server, submit idempoten, satu attempt | P0 | ✅ | refresh/ganti perangkat tidak menambah waktu; submit setelah deadline ditolak |
| FR-CBT-03 | Autosave jawaban + hydrate saat ganti perangkat | P1 | ⬜ | jawaban kembali < 2 detik setelah login ulang |
| FR-CBT-04 | Proctoring: WARN lalu LOCK; unlock hanya oleh guru, tercatat | P0 | 🔶 | siswa tidak bisa unlock; setiap unlock punya alasan + audit |
| FR-CBT-05 | **Deteksi pelanggaran tidak bergantung pada JS klien** | P0 | ⬜ | server mencatat bukti yang tidak bisa dihapus klien; klien tanpa JS tetap dinilai |
| FR-CBT-06 | Koreksi esai: antrean guru + draf AI opsional, keputusan akhir manusia | P0 | 🔶 | tidak ada nilai akhir yang ditetapkan AI tanpa persetujuan guru |
| FR-CBT-07 | Layar "Bekal Ilmu": rangkuman penguasaan konsep tanpa membocorkan soal | P2 | ⬜ | tidak menampilkan teks soal mentah |
| FR-CBT-08 | Proctoring real-time (SSE; polling sebagai fallback) | P1 | ⬜ | status pengawas < 2 detik; reconnect otomatis |
| FR-CBT-09 | Variabel dinamis per siswa (angka/opsi diacak) | P2 | ⬜ | dua siswa mendapat nilai variabel berbeda |
| FR-CBT-10 | Token ujian 6 karakter per sesi/ruangan | P2 | ⬜ | token salah tidak memulai sesi |
| FR-CBT-11 | Uji beban 1.000 sesi serentak | P0 | ⬜ | error 5xx < 1%; p95 submit < 300 ms |

### 7.5 Akademik & kelas

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-AKD-01 | Presensi per kelas/tanggal; satu record per siswa per hari | P0 | ✅ | duplikat ditolak; riwayat tidak bisa ditimpa diam-diam |
| FR-AKD-02 | Izin/sakit dari orang tua per tanggal + lampiran | P0 | ✅ | nama anak berubah status di semua kelas pada tanggal itu |
| FR-AKD-03 | Jurnal mengajar per slot jadwal | P0 | ✅ | jurnal hanya untuk jadwal guru itu |
| FR-AKD-04 | Daily quiz: pool soal, timer forward-only, attempt unik | P1 | 🔶 | tidak bisa mundur soal; waktu per soal divalidasi server |
| FR-AKD-05 | Rekap nilai per mapel yang bisa direproduksi dari data sumber | P1 | ⬜ | nilai yang sama bila dihitung ulang; tidak ada angka hanya-di-UI |
| FR-AKD-06 | Kuesioner sikap dengan filter outlier (MAD) | P2 | ⬜ | satu penilai menyimpang tidak menjatuhkan nilai siswa |
| FR-AKD-07 | Rapor holistik 360° (bobot dapat dikonfigurasi) | P1 | ⬜ | lihat BR-04; versi rapor disimpan |
| FR-AKD-08 | Lencana "Si Paling ..." positif berbasis aturan | P2 | ⬜ | hanya label positif; tidak pernah negatif/merendahkan |
| FR-AKD-09 | Radar keluh kesah: agregat anonim untuk guru, terjemahan empatik untuk ortu | P2 | 🔶 | guru tidak melihat identitas pengeluh |
| FR-AKD-10 | WESMK Rewind akhir semester | P2 | ⬜ | data semester nyata; audio berlisensi |

### 7.6 Kesiswaan & BK

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-DSC-01 | Pasal tata tertib + pencatatan pelanggaran + poin | P0 | ✅ | poin masuk ledger sikap; bisa diaudit |
| FR-DSC-02 | Auto-trigger pelanggaran dari gerbang dan alpa kelas | P1 | 🔶 | sumber otomatis tercatat; tidak bisa dihapus kesiswaan |
| FR-DSC-03 | Peer report anonim yang **selalu** diteruskan ke BK | P0 | 🔶 | satu laporan pun masuk antrean BK; tidak butuh 10 laporan |
| FR-DSC-04 | Verifikasi laporan oleh BK, bukan oleh ambang otomatis | P0 | ⬜ | BK memutuskan valid/tidak; keputusan + alasan tersimpan |
| FR-DSC-05 | Konseling + indeks transformasi 30–60 hari | P2 | 🔶 | status monitoring/recovered/relapsed konsisten |
| FR-DSC-06 | Surat panggilan orang tua ber-PDF + QR verifikasi | P1 | 🔶 | nomor surat otomatis; QR mengarah ke `/verify/{hash}` |
| FR-DSC-07 | Catatan konseling hanya untuk BK (bukan guru/kepsek) | P0 | 🔶 | scoping diuji lintas peran |

### 7.7 Piket

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-PKT-01 | Radar kelas kosong dari jadwal nyata | P1 | ✅ | kelas tanpa jurnal 15 menit setelah jam mulai ditandai |
| FR-PKT-02 | Penugasan guru inval + poin kontribusi | P1 | ✅ | tercatat siapa menggantikan siapa |
| FR-PKT-03 | Log gerbang: terlambat, izin keluar | P1 | ✅ | tervalidasi NISN, tidak bisa diedit sembarangan |
| FR-PKT-04 | Alert otomatis ke piket/guru inval | P2 | ⬜ | notifikasi in-app minimal |

### 7.8 PKL, BKK, karier

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-PKL-01 | Data mitra DUDI + titik geofence (lat/lng/radius) | P1 | 🔶 | tersimpan di tabel, bukan blob |
| FR-PKL-02 | **Check-in PKL divalidasi server: koordinat dari perangkat, dihitung Haversine, status jujur** | P0 | ⬜ | tidak ada koordinat karangan; di luar radius → ditolak, bukan "berhasil" |
| FR-PKL-03 | Jurnal harian + foto kerja + approval DUDI dan guru | P1 | 🔶 | foto dari unggahan nyata; tidak ada URL stok |
| FR-PKL-04 | BKK: lowongan, lamaran 1-klik, status seleksi | P2 | ✅ | satu lamaran per siswa per lowongan |
| FR-PKL-05 | Tracer study BMW lulusan | P2 | ✅ | rekap bekerja/kuliah/wirausaha |
| FR-PKL-06 | Konsultasi karier ortu–BK | P2 | ✅ | jadwal + status + catatan BK |

### 7.9 Admin TU, surat, Dapodik

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-TU-01 | Verifikasi berkas siswa dengan alasan penolakan | P0 | ✅ | status: belum upload / menunggu / valid / ditolak |
| FR-TU-02 | Surat resmi: nomor otomatis, PDF, QR verifikasi | P1 | 🔶 | QR memverifikasi hash server, bukan ID |
| FR-TU-03 | Ekspor nilai ke format e-Rapor; impor Excel dengan validasi NISN/NIK | P2 | 🔶 | baris cacat ditolak dengan alasan |
| FR-TU-04 | Sinkronisasi Dapodik (minimal ekspor/impor, bukan sekadar log) | P2 | 🔶 | laporan hasil, bukan tombol tanpa efek |
| FR-TU-05 | Object storage untuk dokumen & foto (S3/R2) | P2 | ⬜ | presigned upload; tidak menumpuk di Postgres |

### 7.10 Kepala sekolah, developer, operasional

| ID | Kebutuhan | Pri | Status | Kriteria terima |
|---|---|---|---|---|
| FR-EXE-01 | KPI: kehadiran, kas, jam kosong, serapan lulusan — dari tabel | P1 | 🔶 | angka bisa ditelusuri; tidak dari blob demo |
| FR-EXE-02 | E-sign: hash + HMAC + audit + PDF bertanda tangan | P1 | 🔶 | PDF bisa diverifikasi lewat QR |
| FR-EXE-03 | Approval reversal dengan OTP acak kriptografis | P0 | 🔶 | OTP tidak pernah tampil di halaman staf lain |
| FR-DEV-01 | Bug report + ubah status + audit | P2 | ✅ | status hanya developer |
| FR-DEV-02 | Audit viewer (filter aktor/aksi/waktu) untuk admin & kepsek | P2 | ⬜ | append-only, tidak bisa dihapus |
| FR-OPS-01 | Backup harian + restore drill terdokumentasi | P0 | ⬜ | RPO ≤ 15 menit, RTO ≤ 2 jam |
| FR-OPS-02 | Monitoring: health, error rate, latency, job gagal + alert | P0 | ⬜ | ada yang memberi tahu saat rusak |
| FR-OPS-03 | **Produksi tidak pernah men-seed data demo** | P0 | ⬜ | DB kosong di production → state kosong + onboarding, bukan 42 KB data contoh |

---

## 8. Aturan bisnis

### BR-01 — Gatekeeper SPP
Ujian hanya bisa dimulai jika **salah satu** benar: (a) tagihan periode ujian berstatus lunas,
(b) ada dispensasi aktif, (c) ada tiket darurat yang masih berlaku. Keputusan dibuat **di server**
pada endpoint mulai ujian, bukan dengan menyembunyikan tombol. Dispensasi tidak mengubah piutang.

### BR-02 — Dispensasi & tiket darurat
Dispensasi 7 hari wajib punya alasan + surat perjanjian, tercatat siapa yang memberi.
Tiket darurat 1 sesi (2 jam) untuk gangguan bank nasional; tidak memperpanjang piutang,
hanya membuka satu sesi ujian. Keduanya masuk audit dan tidak bisa dihapus.

### BR-03 — Uang tidak pernah dihapus
`financial_audit_ledgers` append-only. Koreksi hanya lewat entri pembalik. OTP reversal:
6 digit dari **crypto/rand**, TTL ≤ 5 menit, sekali pakai, hanya ditampilkan ke kepala sekolah
pada saat menerbitkan, dan tidak pernah disimpan di ledger/URL.

### BR-04 — Rapor holistik
Bobot awal 35% ujian / 25% kuis harian / 25% sikap / 15% kehadiran, **dapat dikonfigurasi
sekolah** dan disimpan berversi. Syarat: (a) setiap komponen dapat dihitung ulang dari data
sumber; (b) nilai esai dari AI hanya draf, disetujui guru; (c) rapor tidak menggantikan e-Rapor
resmi; (d) tidak menampilkan ranking. Formula final harus disetujui wakil kurikulum (§16, D-05).

### BR-05 — Lencana positif
Hanya label positif dan spesifik keahlian ("Si Paling Presisi Menyambung Fiber"). Daftar label
dikurasi manusia. Dilarang label yang menyiratkan kekurangan, keterlambatan, atau perilaku buruk.

### BR-06 — Peer report
Setiap laporan langsung masuk antrean BK. Tidak ada hukuman otomatis. Ambang jumlah laporan
hanya boleh dipakai untuk **prioritas penanganan**, bukan untuk memvalidasi kebenaran.
Identitas pelapor disimpan terenkripsi untuk perlindungan hukum, tidak pernah ditampilkan.
Penalti laporan palsu hanya boleh diputuskan BK setelah pemeriksaan.

### BR-07 — PKL
Check-in memakai koordinat yang benar-benar dikirim perangkat. Server menghitung jarak
Haversine, menyimpan `distance_meters` dan status sebenarnya. Di luar radius → gagal dengan
pesan jelas, bukan "berhasil". Verifikasi EXIF hanya jika file foto benar-benar diunggah;
tidak boleh ada nilai default `true`. Tidak ada koordinat cadangan yang dikarang server.

### BR-08 — Anti-curang
Bertingkat dan manusiawi: pelanggaran fokus pertama → peringatan (terlihat guru), tiga peringatan
→ sesi terkunci. Unlock hanya oleh pengajar dengan alasan tercatat. **Tidak ada "lock permanen"**
yang bergantung pada event browser; siswa yang kehilangan fokus karena notifikasi darurat tidak
boleh kehilangan ujiannya. Deterrence utama: timer server, acak urutan soal, watermark identitas.
Obfuskasi font/honeypot **tidak dipakai** karena merusak aksesibilitas tanpa menambah keamanan
nyata (tidak menghentikan HP kedua).

### BR-09 — Waktu ujian
Deadline disimpan per sesi di server. Tidak ada perpanjangan dari klien. Perpanjangan hanya
lewat dispensasi yang tercatat. Submit setelah deadline ditolak kecuali ada dispensasi.

### BR-10 — Kejujuran data
Jalur produksi tidak boleh membuat nilai default yang terlihat seperti data nyata
(nama perusahaan, foto stok, jumlah cluster, "1340 record sukses"). Data contoh hanya boleh
dimuat lewat flag eksplisit di lingkungan non-produksi.

### BR-11 — Privasi (UU PDP)
Kumpulkan seminimal mungkin: IP dan device fingerprint hanya untuk keamanan dengan retensi
terbatas (≤90 hari); catatan konseling dan keluhan privat hanya untuk BK; nomor WA orang tua
tidak pernah ditampilkan ke peran lain; data siswa tidak dikirim ke penyedia AI tanpa
anonimisasi.

### BR-12 — Notifikasi
WA hanya untuk yang mendesak: absensi/alpa, kwitansi, status ujian, surat panggilan.
Pengumuman umum lewat in-app/email. Semua pengiriman lewat antrean dengan status dan retry.

---

## 9. Kebutuhan non-fungsional

| Kategori | Target | Cara membuktikan |
|---|---|---|
| Performa | halaman portal p95 < 500 ms; submit ujian p95 < 300 ms | ukur di staging |
| Beban | 1.000 sesi CBT serentak, error 5xx < 1% | k6 sebelum rilis |
| Ketersediaan | 99,5% pada jam sekolah | monitoring + insiden |
| Keamanan | 0 P0/P1 terbuka; semua mutasi ber-policy; secret fail-closed | audit + test IDOR |
| Privasi | retensi terdokumentasi; PII tidak masuk AI | review kode + DPA |
| Aksesibilitas | WCAG 2.1 AA dasar; keyboard; kontras; 48px | audit manual + axe |
| Maintainability | domain test; migrasi idempoten; `go vet`/`test` hijau | CI |
| Biaya | ≤ Rp 600.000/bulan untuk 1 sekolah pilot | tagihan bulanan |
| Observability | request ID, log terstruktur, metrik, alert | dashboard |

---

## 10. Arsitektur & batasan teknis (terkunci)

**Keputusan: stack repo dipertahankan; blueprint V3 tidak dipakai sebagai resep teknis.**

| Lapisan | Yang dipakai | Yang ditolak dari blueprint V3 | Alasan |
|---|---|---|---|
| Bahasa | Go 1.26 | Go 1.23 | repo sudah 1.26 |
| Router | `net/http` ServeMux stdlib | Fiber v2 / Chi | nol dependency tambahan; sudah jalan |
| UI | templ + HTMX 2 + Alpine | React/Vue/Next, Tailwind, DaisyUI, Preline | tanpa build step; `AGENTS.md` §12 |
| CSS | `internal/ui/assets/{app,landing}.css` tangan | Tailwind config | tidak ada Node di produksi |
| Data | pgx v5 + SQL manual | sqlc codegen, GORM | sudah konsisten; sqlc tidak ada di repo |
| Struktur | `internal/{domain,store,state,httpapi,ui}` | `internal/modules/*` | 21k baris sudah mengikuti struktur ini |
| Tabel | 75 tabel di 17 migrasi | "38 tabel" | hitung ulang dari migrasi, bukan dari dokumen |
| Desain | **SFS skin**: crimson `#C60C46`, amber `#FAA21B`, teal `#00AFA9`, Poppins/PT Serif | navy `#0B1730`, gold `#E8B84A`, Plus Jakarta Sans / IBM Plex Mono | token sudah dipakai seluruh portal; mengganti = menulis ulang UI |
| Sesi | Redis, 8 jam, cookie Lax + CSRF | 12 jam, SameSite=Strict | konsisten dengan CSRF yang ada |
| API | JSON `/api/*` **dan** HTML | hanya partial HTMX | API dipakai test/E2E dan integrasi |

**Yang tetap diadopsi dari blueprint:** pemisahan tegas data vs tampilan, gatekeeper di server,
ledger append-only, timer server, proctoring, antrean pekerjaan, object storage, dan
pengalaman "Bekal Ilmu"/Rewind sebagai tujuan produk (bukan sebagai arsitektur).

### 10.1 Gaya visual

Wajib mengikuti `AGENTS.md` §12 (SFS skin, header landing, radius satu sisi, pill button,
breakpoint 1080/900/560). **Tidak ada perubahan palet/font** tanpa persetujuan eksplisit pemilik
produk. Blueprint V3 meminta palet navy–gold; itu **ditolak** untuk rilis ini karena akan
membuang konsistensi 5.950 baris templ dan melanggar aturan repo.

---

## 11. Data & migrasi

Sumber kebenaran masih bertahap: `app_state` (JSONB) → tabel domain, satu agregat per PR.

| Domain | Tabel | Baca | Tulis | Langkah berikut |
|---|---|---|---|---|
| Profil siswa | `students` | ✅ fallback blob | shadow | bekukan key blob |
| Tagihan & ledger | `tuition_invoices`, `financial_audit_ledgers` | ✅ | shadow | jadikan satu-satunya sumber |
| Presensi | `attendances` | ✅ | shadow | bekukan blob |
| Bank soal & sesi | `exams`, `exam_questions`, `exam_sessions` | ✅ | shadow | bekukan blob |
| PKL & BKK | `pkl_*`, `bkk_*` | ✅ | shadow | bekukan blob |
| Kelas, jadwal, tahun | `academic_years`, `classrooms`, `schedules` | ✅ | langsung | — |
| Operasional portal | `017` (gerbang, inval, jurnal, izin) | ✅ | langsung | — |
| Akun, MFA, audit | `users`, `mfa_*`, `auth_login_events` | ✅ | langsung | — |
| Tugas, pelanggaran, surat, OTP, refleksi | — | ❌ blob | ❌ blob | migrasi per agregat |

Aturan migrasi: file baru bernomor, idempoten, tidak mengedit migrasi yang sudah diterapkan,
satu agregat per PR, rollback lewat feature flag domain.

**Temuan penting:** `app_state` di-seed otomatis dari `internal/state/default_state.json`
(42 KB, termasuk data siswa fiktif dan OTP kepala sekolah). Lihat review P0-1 — ini harus
ditutup sebelum pilot.

---

## 12. Metrik keberhasilan

| Area | Metrik | Target pilot |
|---|---|---|
| Adopsi | guru yang mengisi jurnal per minggu | ≥ 80% |
| Adopsi | wali yang membuka portal per bulan | ≥ 60% |
| Keuangan | tagihan terbayar tepat waktu | naik 10 poin dari baseline |
| Keuangan | selisih rekonsiliasi | 0 |
| Ujian | sesi tanpa insiden teknis | ≥ 99% |
| Ujian | pelanggaran yang ditindaklanjuti | 100% punya catatan pengawas |
| Integritas | record dibuat tanpa input nyata | 0 |
| Operasional | insiden yang terdeteksi user sebelum monitoring | 0 |
| Dukungan | bug kritis selesai | < 3 hari |

---

## 13. Risiko & mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Data demo terbawa ke produksi | sekolah melihat data anak fiktif; kredensial/OTP bocor | FR-OPS-03, test produksi |
| Gatekeeper/geofence hanya di UI | aturan bisnis bisa dilewati | BR-01, BR-07, test endpoint langsung |
| AI dipakai sebagai penentu nilai | keberatan orang tua, masalah hukum | BR-04, draf saja + persetujuan guru |
| Formula rapor tidak sesuai kurikulum | rapor tidak diakui | D-05, konfigurasi + persetujuan kurikulum |
| Peer report disalahgunakan | fitnah / kasus asli diabaikan | BR-06, BK memutuskan |
| Timeline terlalu optimistis | rilis setengah jadi | rilis 1 dibatasi §6.1, gate §14 |
| Provider VA/WA terlambat | keuangan & notifikasi tertahan | adapter + fake provider; fitur tetap jalan tanpa integrasi |
| Cutover blob meluas | dua sumber kebenaran permanen | satu agregat per PR, feature flag |
| Beban CBT melebihi kapasitas | ujian gagal | load test sebelum pilot, fallback polling |
| Kehilangan data | tidak bisa pulih | backup + restore drill sebelum data nyata |

---

## 14. Roadmap & definisi selesai

Urutan ini menggantikan roadmap 12 minggu blueprint V3 karena repo sudah punya fondasi dan
blueprint V3 mengasumsikan mulai dari nol.

| Fase | Isi | Durasi | Gate |
|---|---|---|---|
| **0 — Integritas** | P0/P1 review: seed demo, geofence PKL, gatekeeper, peer-report, OTP, `/verify` DUDI, cluster karangan | 2 minggu | 0 record karangan; test endpoint langsung hijau |
| **A — Aman** | ✅ selesai 23 Nov | — | P0/P1 audit lama tertutup |
| **B — Platform** | worker/queue, storage, observability, backfill, sisa authz | 3 minggu | worker & storage jalan di staging |
| **C — Uang nyata** | provider VA, rekonsiliasi, auto-billing, PDF kwitansi | 3 minggu | ledger = gateway + kas |
| **D — CBT** | timer server, autosave/hydrate, SSE, uji 1.000 sesi | 3 minggu | load test lulus |
| **E — Akademik** | rekap nilai, rapor 360 reproducible, badge | 2 minggu | nilai bisa dihitung ulang |
| **F — PKL/BKK** | geofence nyata, token DUDI, tracer study | 2 minggu | tidak ada check-in palsu |
| **G — Peran lain** | kesiswaan, piket, TU, kepsek, developer | 3 minggu | E2E 9 peran + test IDOR |
| **H — Integrasi** | WA, notifikasi, job terjadwal | 2 minggu | setiap job punya status & alert |
| **I — Go-live** | backup drill, monitoring, a11y, pilot | 2 minggu | checklist hijau |

**Definisi selesai satu alur** (dipakai di semua fase):

1. Data dari tabel/domain, bukan blob baru.
2. Otorisasi & aturan bisnis diverifikasi di server.
3. Audit: aktor, waktu, alasan.
4. Idempoten; aksi destruktif berkonfirmasi.
5. Error dan empty state jelas; tidak ada sukses palsu.
6. Ada test (unit + integrasi; E2E bila menyentuh uang/ujian).
7. Tidak ada data demo atau nilai default karangan di jalur produksi.

---

## 15. Ketergantungan & keputusan pemilik produk

| ID | Keputusan | Pilihan | Rekomendasi | Dibutuhkan sebelum |
|---|---|---|---|---|
| D-01 | Palet visual: SFS (crimson) vs blueprint V3 (navy–gold) | tetap / ganti | **tetap SFS**; ganti = proyek UI terpisah | sekarang |
| D-02 | Peran yayasan | tidak ada / `trustee` read-only | tidak ada di rilis 1 | Fase G |
| D-03 | Provider VA | Midtrans / Xendit / lain | pilih yang bisa rekonsiliasi harian + sandbox | Fase C |
| D-04 | Provider WA | Fonnte / WAHA / lain | yang mendukung webhook + status kirim | Fase H |
| D-05 | Formula rapor | 35/25/25/15 / formula sekolah | konfigurabel, disetujui kurikulum | Fase E |
| D-06 | Peer report | ambang otomatis / BK memutuskan | **BK memutuskan** | Fase 0 |
| D-07 | Retensi data (IP, log ujian, konseling) | 30/90/365 hari | 90 hari untuk log teknis; konseling sesuai kebijakan sekolah | sebelum pilot |
| D-08 | Hosting | VPS sendiri / Render+Neon+Upstash | VPS untuk pilot nyata; gratis untuk demo | Fase I |
| D-09 | Lisensi audio Rewind | buat sendiri / lisensi | buat sendiri; jangan pakai lagu komersial | Fase E |
| D-10 | Cakupan pilot | 1 kelas / 1 jurusan / 1 sekolah | 1 jurusan, data terbatas, bukan data anak nyata di awal | Fase 0 |

---

## 16. Lampiran — keputusan atas blueprint V3

| Bagian blueprint | Keputusan | Alasan |
|---|---|---|
| 10 akar masalah | **diadopsi** sebagai dasar masalah (§2) | relevan dan spesifik |
| 7 pilar filosofi | **diadopsi** sebagai prinsip (§5) | sejalan dengan falsafah repo |
| 8 peran | **dikoreksi jadi 9** | `developer` sudah ada dan dibutuhkan |
| Go 1.23 + Fiber/Chi | **ditolak** | repo Go 1.26 + stdlib |
| Tailwind + DaisyUI/Preline | **ditolak** | melanggar aturan repo, butuh build step |
| Palet navy/teal/gold + Plus Jakarta | **ditolak untuk rilis ini** | bertentangan dengan SFS skin yang terkunci |
| `internal/modules/*` | **ditolak** | struktur repo sudah `domain/store/state` |
| sqlc | **ditolak** | repo memakai pgx manual |
| 38 tabel | **dikoreksi** | 75 tabel nyata di 17 migrasi |
| Lock permanen 1,5 detik | **diubah** jadi WARN→LOCK bertingkat (BR-08) | risiko salah kunci & aksesibilitas |
| Shadow DOM + obfuskasi font + honeypot | **ditolak** | security theater; merusak a11y |
| Peer report ≥10 laporan/3 klaster | **diubah** jadi BK memutuskan (BR-06) | ambang karangan; risiko fitnah & kasus terlewat |
| Rapor 35/25/25/15 sebagai formula tetap | **diubah** jadi konfigurabel (BR-04) | kepatuhan kurikulum |
| Gatekeeper di middleware | **diadopsi** | saat ini belum ada di server (review P1-1) |
| VA + rekonsiliasi + ledger append-only | **diadopsi** | sudah sebagian ada |
| Timer server + proctoring | **diadopsi** | sudah sebagian ada |
| Roadmap 12 minggu/2 developer | **diganti** (§14) | repo bukan greenfield; 9 fase tersisa |
| OPEX Rp 385–610 rb/bulan | **diterima sebagai target**, bukan janji | perlu load test & tagihan nyata |
| Multi-subdomain | **ditolak** | satu portal lebih sederhana untuk cookie/CSRF |
| Viva La Vida / Spotify Wrapped vibe | **diubah** | butuh audio berlisensi sendiri; branding "Rewind" dipertahankan sebagai konsep |

---

## 17. Dokumen terkait

| Dokumen | Peran |
|---|---|
| `AGENTS.md` | aturan kerja & gaya visual (menang atas PRD untuk stack/UI) |
| `docs/PETA-PROYEK.md` | peta proyek & status ringkas |
| `docs/review-2026-12-05.md` | temuan review kode + konflik blueprint |
| `docs/production-readiness.md` | blocker teknis & checklist deploy |
| `docs/master-plan-2026-11-23.md` | rincian fase A–I dan matriks kepemilikan data |
| `docs/pelajaran/` | catatan bug nyata |
