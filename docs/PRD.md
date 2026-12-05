# PRD WESMK v2.1 — Jalur Sampai Beres

**Versi:** 2.1 (menggantikan v2.0)
**Tanggal:** 5 Desember 2026
**Status:** aktif — satu-satunya acuan produk & urutan kerja
**Target GA:** 24 Mei 2027 (1 sekolah, data nyata, 1 semester)
**Basis kode:** `main` @ 5 Des 2026 — 21.564 baris Go, 5.951 baris templ, 17 migrasi, 75 tabel, 49 file test
**Dokumen pendamping:** [`review-2026-12-05.md`](review-2026-12-05.md) (bukti temuan), [`PETA-PROYEK.md`](PETA-PROYEK.md) (peta teknis)

> **Aturan pakai:** dokumen ini menjawab tiga hal — *apa yang dibangun*, *kapan dianggap selesai*,
> dan *apa yang dikerjakan minggu ini*. Setiap ide/celah harus punya baris di §18.3 (gap register)
> atau ditolak. Kalau ada konflik dengan `AGENTS.md` soal stack/gaya visual, `AGENTS.md` menang.

### Perubahan v2.0 → v2.1

| Hal | v2.0 | v2.1 |
|---|---|---|
| Celah fitur & UI | tidak tercatat | **28 celah** terdaftar di §18.3, semuanya punya pemilik |
| Kebutuhan fungsional | 76 FR | **102 FR** (26 baru) |
| M0 | 2 minggu, integritas saja | **3 minggu**, integritas + fondasi tagihan + perbaikan UI |
| M1 | 3–4 minggu | **5 minggu**, platform + administrasi dasar |
| Target GA | 30 April 2027 | **24 Mei 2027** (menutup semua celah menambah ±4 minggu) |
| Hal yang dihapus dari v1.0 | tidak eksplisit | AI advisor, Rewind, ranking guru, badge — diputuskan keluar |

---

## 1. Definisi "BERES"

Selesai berarti satu sekolah menjalankan **satu semester penuh dengan data nyata**, tanpa
developer ikut campur — bukan sekadar semua halaman ada.

### 1.1 Sepuluh syarat GA

| # | Syarat | Bukti yang harus ada |
|---|---|---|
| 1 | 9 peran dipakai harian oleh pengguna nyata | log login & aksi per peran selama 30 hari pilot |
| 2 | Uang tertutup dari ujung ke ujung | tagihan bisa dibuat sekolah, dibayar, masuk ledger; satu bulan penuh selisih **0** |
| 3 | Ujian tidak bisa dicurangi lewat klien | 0 endpoint ujian menerima waktu/kunci/status dari browser; 1.000 sesi lulus |
| 4 | Nilai bisa dipertanggungjawabkan | rapor bisa dihitung ulang dari data sumber; versi tersimpan |
| 5 | Tidak ada data karangan | 0 record tanpa input nyata (geofence, klaster, foto, nama perusahaan) |
| 6 | Bisa dipulihkan | backup harian + restore drill; RPO ≤ 15 menit, RTO ≤ 2 jam |
| 7 | Bisa dioperasikan tanpa developer | operator bisa deploy, rollback, tangani insiden dengan runbook |
| 8 | Aman | 0 P0/P1; matriks IDOR 9 peran hijau; `govulncheck` bersih |
| 9 | Stabil | 30 hari pilot tanpa insiden integritas & tanpa downtime > 30 menit |
| 10 | **Tidak ada celah tanpa pemilik** | setiap baris §18.3 berstatus selesai atau ditunda dengan keputusan tertulis |

### 1.2 Yang **tidak** termasuk syarat beres

Ranking (siswa maupun guru), Rewind, AI narasi rapor, AI advisor, AI empathy, PWA offline,
Dapodik otomatis, multi-sekolah, aplikasi native, BKK lanjutan. Semua ini v1.1 atau tidak
dikerjakan — lihat §6.2 dan §18.3.

---

## 2. Ringkasan produk & status

WESMK adalah ERP SMK: kehadiran, nilai & ujian, SPP, PKL, kesiswaan, surat-menyurat, dan
administrasi TU, dengan 9 peran dan scoping data per peran.

| Aspek | Status 5 Des 2026 |
|---|---|
| UI 9 peran | ✅ lengkap, **tetapi 28 celah operasional** (§18.3) |
| Auth, sesi, MFA, scoping baca | ✅ teruji; scoping HTML masih di lapisan render |
| Nilai & ujian di server | ✅ (kunci jawaban tidak ke siswa) |
| Keuangan | 🔶 terima pembayaran bisa; **buat tagihan & bayar dari UI belum** |
| Administrasi | 🔶 tambah siswa bisa; **edit, guru, mapel, tarif belum** |
| Sumber data | 🔶 blob `app_state` + 5 domain dual-read |
| Integritas data | ❌ masih ada nilai karangan (M0) |
| Operasional | ❌ belum ada backup/monitoring/worker |
| **Layak data nyata** | ❌ **belum — gate G0** |

---

## 3. Masalah → hasil yang dijanjikan

| # | Masalah | Hasil | Diukur lewat |
|---|---|---|---|
| M1 | Ujian tidak bisa dipercaya | waktu & kunci di server; pengawas melihat status; siswa tidak bisa unlock | 0 kebocoran kunci, 0 manipulasi waktu |
| M2 | Uang bocor & menagih menyakitkan | tagihan dibuat sekolah, dibayar, tercatat, bisa direkonsiliasi | selisih rekonsiliasi 0 |
| M3 | Administrasi guru menyita waktu | absensi, jurnal, koreksi, rekap < 10 menit/kelas | waktu isi jurnal per minggu |
| M4 | Disiplin & data siswa tidak jujur | pelanggaran tidak bisa disembunyikan, siswa tidak dihakimi | 100% kasus punya tindak lanjut |
| M5 | Orang tua buta progres 3 tahun | portal wali jelas, biaya tidak mengejutkan, arah lulusan terpetakan | ≥60% wali buka portal/bulan |

---

## 4. Pengguna

**9 peran** (bukan 8 seperti blueprint V3 — `developer` sudah ada dan dibutuhkan untuk audit).

| Peran | Login | Portal | Catatan |
|---|---|---|---|
| Siswa | NISN + sandi | `/student/{tab}` | sub-flag: ketua kelas, sekretaris, alumni, PKL |
| Orang tua | magic link WA | `/parent/{tab}` | 1 akun = 1 anak (multi-anak v1.1) |
| Guru | NIP + sandi | `/teacher/{tab}` | mapel, pengawas, wali kelas, pembimbing PKL |
| Kesiswaan/BK | sandi | `/discipline/{tab}` | satu-satunya yang boleh lihat catatan konseling |
| Piket | sandi | `/piket/{tab}` | radar, inval, gerbang |
| Bendahara | sandi + MFA | `/treasurer/{tab}` | pemegang PIN kas |
| Admin TU | sandi + MFA | `/admin/{tab}` | master data, berkas, surat |
| Kepala sekolah | sandi + MFA | `/headmaster/{tab}` | KPI, approval, e-sign |
| Developer | sandi + MFA | `/developer/{tab}` | bug report, audit |

Yayasan bukan peran di v1.0 (D-02). Publik: `/`, `/login`, `/login/mfa`, `/verify/{hash}`,
`/pkl/approve/{token}`, `/contact`.

---

## 5. Prinsip yang tidak bisa ditawar

| ID | Prinsip | Konsekuensi |
|---|---|---|
| P1 | Server pemegang kebenaran | waktu, skor, saldo, status kunci, PIN, OTP, kunci jawaban tidak dari klien |
| P2 | Jangan mengarang data | tidak ada koordinat/cluster/foto/nama perusahaan cadangan di produksi |
| P3 | Tidak ada hukuman otomatis | AI dan ambang angka tidak menjatuhkan sanksi tanpa manusia |
| P4 | Minimisasi data publik | `/verify` hanya menjawab kode yang dikirim |
| P5 | Satu sumber kebenaran per agregat | blob **atau** tabel, bukan keduanya permanen |
| P6 | Aksesibilitas bukan tambahan | kontras AA, fokus terlihat, 48px, bisa tanpa mouse |
| P7 | Kalau tidak bisa di-backup & dipantau, belum selesai | backup, health, alert = bagian DoD |
| P8 | **Tidak ada UI palsu** | tidak ada tombol mati, label yang menjanjikan fitur tidak ada, atau ranking yang tidak bisa dipertanggungjawabkan |

---

## 6. Ruang lingkup

### 6.1 v1.0 — GA (target 24 Mei 2027)

Integritas (M0), platform + administrasi dasar (M1), keuangan penuh (M2), CBT (M3),
akademik & rapor (M4), peran lain + rekap + pembersihan UI (M5), pilot (M6).

Termasuk celah yang **wajib** agar sekolah bisa jalan: buat tagihan, tarif, bayar dari UI,
edit siswa, profil guru, master mapel/jurusan, ganti sandi mandiri, profil sekolah, rekap
presensi, jadwal, arsip kwitansi, inbox, audit viewer, ekspor.

### 6.2 v1.1 — setelah GA

Rewind, AI advisor, AI empathy, lencana "Si Paling", multi-anak per wali, PWA,
SSE penuh bila belum, e-Rapor dua arah, Dapodik otomatis, BKK lanjutan, dan
pembinaan guru berbasis bukti (bukan peringkat — lihat BR-14).

### 6.3 Tidak dikerjakan

Ranking siswa/publik, fitur sosial, marketplace, LMS/video, aplikasi native, multi-tenant,
chatbot siswa.

---

## 7. Arsitektur & batasan terkunci

| Lapisan | Dipakai | Ditolak dari blueprint V3 | Alasan |
|---|---|---|---|
| Bahasa | Go 1.26 | Go 1.23 | sudah 1.26 |
| Router | `net/http` ServeMux | Fiber/Chi | nol dependency baru |
| UI | templ + HTMX 2 + Alpine | React/Vue/Tailwind/DaisyUI | tanpa build step (`AGENTS.md` §12) |
| CSS | `internal/ui/assets/*.css` tangan | Tailwind | tidak ada Node di produksi |
| Data | pgx v5 + SQL manual | sqlc/GORM | konsistensi repo |
| Struktur | `internal/{domain,store,state,httpapi,ui}` | `internal/modules/*` | 21k baris sudah begini |
| Desain | SFS skin: crimson `#C60C46`, amber `#FAA21B`, teal `#00AFA9`, Poppins/PT Serif | navy/gold + Plus Jakarta | 5.951 baris templ memakai token ini |
| Sesi | Redis 8 jam, cookie Lax + CSRF | 12 jam, Strict | sudah berjalan & teruji |

**Diadopsi dari blueprint:** gatekeeper server, ledger append-only, timer server, proctoring,
antrean pekerjaan, object storage, "Bekal Ilmu"/Rewind sebagai tujuan produk.

---

## 8. Kebutuhan fungsional

Legenda: ✅ jalan & teruji · 🔶 sebagian · ⬜ belum. Prioritas: **P0** wajib sebelum data nyata,
**P1** wajib GA, **P2** v1.1.

### 8.1 Publik & auth
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-PUB-01 | Landing publik, responsif, tanpa data siswa | P1 | ✅ |
| FR-PUB-02 | Login kredensial + rate limit 5/10 menit | P0 | ✅ |
| FR-PUB-03 | MFA wajib untuk 4 peran | P0 | ✅ |
| FR-PUB-04 | Magic link ortu sekali pakai 5 menit, POST | P0 | ✅ |
| FR-PUB-05 | `/verify` HMAC, hanya kode yang dikirim, tanpa daftar | P0 | 🔶 |
| FR-PUB-06 | Approval jurnal DUDI dengan **token per-jurnal** | P0 | ⬜ |
| FR-PUB-07 | Satu sesi aktif per akun | P1 | ✅ |
| FR-PUB-08 | `/security`: TOTP, recovery, sesi, riwayat login | P1 | ✅ |
| FR-PUB-09 | Halaman 404 beridentitas (navigasi + jalan kembali) | P2 | ⬜ |

### 8.2 Identitas & master data
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-IDN-01 | Onboarding siswa + akun + wali dalam satu transaksi | P0 | ✅ |
| FR-IDN-02 | Satu wali untuk beberapa anak | P2 | ⬜ |
| FR-IDN-03 | Tahun ajaran aktif tunggal, kelas, jadwal | P0 | ✅ |
| FR-IDN-04 | Rollover tahun ajaran + audit | P1 | ✅ |
| FR-IDN-05 | Profil sekolah + tarif SPP per tahun | P0 | ⬜ |
| FR-IDN-06 | Impor CSV siswa/guru + laporan baris gagal | P2 | ⬜ |
| FR-IDN-07 | Ubah peran akun + audit | P2 | ⬜ |
| FR-IDN-08 | **Edit & nonaktifkan siswa** (NISN, nama, kelas, wali) + audit | P0 | ⬜ |
| FR-IDN-09 | **CRUD profil pendidik** (NIP, mapel, wali kelas) terpisah dari akun | P0 | ⬜ |
| FR-IDN-10 | **Master jurusan & mata pelajaran** | P0 | ⬜ |
| FR-IDN-11 | **Ganti kata sandi mandiri + alur lupa sandi** (token sekali pakai) | P0 | ⬜ |
| FR-IDN-12 | **Onboarding Admin TU terpandu** (checklist urutan tahun → jurusan → guru → kelas → siswa) | P1 | ⬜ |
| FR-IDN-13 | Profil sekolah (nama, alamat, logo, kepsek) untuk kop surat | P1 | ⬜ |

### 8.3 Keuangan
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-FIN-01 | Tagihan bulanan otomatis + diskon KIP/beasiswa | P1 | 🔶 |
| FR-FIN-02 | VA: intent + callback HMAC + idempoten | P0 | 🔶 |
| FR-FIN-03 | Rekonsiliasi harian + alert selisih | P1 | ⬜ |
| FR-FIN-04 | Kas tunai PIN 6 digit + kwitansi bernomor | P0 | ✅ |
| FR-FIN-05 | Ledger append-only + reversal OTP acak | P0 | 🔶 |
| FR-FIN-06 | Dispensasi 7 hari + tiket darurat 1 sesi | P0 | 🔶 |
| FR-FIN-07 | Gatekeeper SPP **di server** saat mulai ujian | P0 | ⬜ |
| FR-FIN-08 | Reminder WA H-3/H-0/H+3/H+7 | P2 | ⬜ |
| FR-FIN-09 | Laporan kas, tunggakan, rekap | P1 | 🔶 |
| FR-FIN-10 | Refund/void lewat entri pembalik | P1 | 🔶 |
| FR-FIN-11 | **Tarif & jenis tagihan** (SPP, PKL, UKK, seragam) per tahun/jurusan | P0 | ⬜ |
| FR-FIN-12 | **Buat tagihan periode** (manual & massal, idempoten, bisa dibatalkan) | P0 | ⬜ |
| FR-FIN-13 | **UI pembayaran untuk siswa/ortu**: instruksi VA, salin nomor, status, riwayat | P0 | ⬜ |
| FR-FIN-14 | **Arsip kwitansi + unduh PDF** ber-QR | P1 | ⬜ |
| FR-FIN-15 | **Ekspor kas & tunggakan** (CSV/Excel) | P1 | ⬜ |

### 8.4 CBT & ujian
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-CBT-01 | Bank soal + rubrik; kunci hanya di server | P0 | ✅ |
| FR-CBT-02 | Deadline server, submit idempoten, satu attempt | P0 | ✅ |
| FR-CBT-03 | Autosave + hydrate ganti perangkat | P1 | ⬜ |
| FR-CBT-04 | WARN→LOCK, unlock hanya guru + audit | P0 | 🔶 |
| FR-CBT-05 | Deteksi tidak bergantung JS klien | P0 | ⬜ |
| FR-CBT-06 | Esai: antrean guru, AI draf, keputusan manusia | P0 | 🔶 |
| FR-CBT-07 | Layar "Bekal Ilmu" tanpa bocor soal | P2 | ⬜ |
| FR-CBT-08 | Proctoring SSE + fallback polling | P1 | ⬜ |
| FR-CBT-09 | Variabel dinamis per siswa | P2 | ⬜ |
| FR-CBT-10 | Token ujian 6 karakter | P2 | ⬜ |
| FR-CBT-11 | Uji beban 1.000 sesi | P0 | ⬜ |
| FR-CBT-12 | **Timer mulai saat sesi benar-benar dimulai** (setelah layar penuh), bukan saat halaman dibuka | P0 | ⬜ |
| FR-CBT-13 | **Menu ujian hanya muncul saat ada jadwal aktif** | P1 | ⬜ |

### 8.5 Akademik
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-AKD-01 | Presensi per kelas/tanggal, satu record/hari | P0 | ✅ |
| FR-AKD-02 | Izin/sakit ortu per tanggal | P0 | ✅ |
| FR-AKD-03 | Jurnal mengajar per slot | P0 | ✅ |
| FR-AKD-04 | Daily quiz: pool, timer forward-only, attempt unik | P1 | 🔶 |
| FR-AKD-05 | Rekap nilai reproducible dari data sumber | P1 | ⬜ |
| FR-AKD-06 | Kuesioner sikap + filter outlier MAD | P2 | ⬜ |
| FR-AKD-07 | Rapor 360° konfigurabel + berversi | P1 | ⬜ |
| FR-AKD-08 | Lencana "Si Paling …" positif | P2 | ⬜ |
| FR-AKD-09 | Radar keluh kesah agregat anonim | P2 | 🔶 |
| FR-AKD-10 | WESMK Rewind | P2 | ⬜ |
| FR-AKD-11 | **Rekap presensi siswa/kelas per bulan/semester + ekspor** | P1 | ⬜ |
| FR-AKD-12 | **Jadwal mingguan untuk siswa & orang tua** | P1 | ⬜ |
| FR-AKD-13 | **Validasi kehadiran guru oleh ≥2 pengurus kelas** (bukan satu orang, bukan dasar penilaian kinerja tunggal) | P1 | 🔶 |

### 8.6 Kesiswaan & BK
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-DSC-01 | Pasal + pelanggaran + poin | P0 | ✅ |
| FR-DSC-02 | Auto-trigger gerbang & alpa kelas | P1 | 🔶 |
| FR-DSC-03 | Peer report anonim, **selalu** masuk BK | P0 | 🔶 |
| FR-DSC-04 | BK memutuskan valid/tidak + alasan | P0 | ⬜ |
| FR-DSC-05 | Konseling + indeks transformasi | P2 | 🔶 |
| FR-DSC-06 | Surat panggilan PDF + QR | P1 | 🔶 |
| FR-DSC-07 | Catatan konseling hanya BK | P0 | 🔶 |
| FR-DSC-08 | **Riwayat kasus & arsip surat panggilan** (bukan hanya form input) | P1 | ⬜ |

### 8.7 Piket
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-PKT-01 | Radar kelas kosong dari jadwal nyata | P1 | ✅ |
| FR-PKT-02 | Penugasan inval + poin | P1 | ✅ |
| FR-PKT-03 | Log gerbang tervalidasi NISN | P1 | ✅ |
| FR-PKT-04 | Alert otomatis 15 menit | P2 | ⬜ |
| FR-PKT-05 | **Riwayat keterlambatan & izin keluar** + rekap harian | P1 | ⬜ |

### 8.8 PKL, BKK, karier
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-PKL-01 | Mitra DUDI + geofence di tabel | P1 | 🔶 |
| FR-PKL-02 | Check-in server-validated, status jujur | P0 | ⬜ |
| FR-PKL-03 | Jurnal + foto nyata + approval DUDI/guru | P1 | 🔶 |
| FR-PKL-04 | BKK lowongan + lamaran | P2 | ✅ |
| FR-PKL-05 | Tracer study BMW | P2 | ✅ |
| FR-PKL-06 | Konsultasi karier ortu–BK | P2 | ✅ |

### 8.9 Admin TU, surat, Dapodik
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-TU-01 | Verifikasi berkas + alasan penolakan | P0 | ✅ |
| FR-TU-02 | Surat resmi: nomor, PDF, QR | P1 | 🔶 |
| FR-TU-03 | Ekspor e-Rapor + impor Excel tervalidasi | P2 | 🔶 |
| FR-TU-04 | Dapodik ekspor/impor dengan laporan | P2 | 🔶 |
| FR-TU-05 | Object storage S3/R2 | P2 | ⬜ |
| FR-TU-06 | **Arsip surat resmi + unduh PDF** | P1 | ⬜ |

### 8.10 Eksekutif, developer, ops
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-EXE-01 | KPI dari tabel | P1 | 🔶 |
| FR-EXE-02 | E-sign hash + HMAC + PDF | P1 | 🔶 |
| FR-EXE-03 | Approval reversal dengan OTP acak | P0 | 🔶 |
| FR-EXE-04 | **Ringkasan dampak guru privat** (tanpa peringkat; untuk pembinaan 1:1) | P1 | ⬜ |
| FR-EXE-05 | AI advisor sekolah | P2 | 🔶 |
| FR-DEV-01 | Bug report + status | P2 | ✅ |
| FR-DEV-02 | Audit viewer | P1 | ⬜ |
| FR-DEV-03 | Satu halaman status sistem (hapus duplikasi developer/kepsek) | P2 | 🔶 |
| FR-OPS-01 | Backup harian + restore drill | P0 | ⬜ |
| FR-OPS-02 | Monitoring + alert | P0 | ⬜ |
| FR-OPS-03 | Produksi tidak men-seed data demo | P0 | ⬜ |
| FR-OPS-04 | **Inbox notifikasi in-app** (tagihan, ujian, jurnal, dispensasi) | P1 | ⬜ |
| FR-OPS-05 | **Audit viewer** untuk admin & kepsek (filter aktor/aksi/waktu) | P1 | ⬜ |
| FR-UI-01 | **Hygiene UI**: tidak ada tombol mati, copy konsisten Bahasa Indonesia, label tidak menjanjikan fitur yang belum ada | P1 | ⬜ |

---

## 9. Aturan bisnis final

| ID | Aturan |
|---|---|
| BR-01 | Ujian hanya mulai jika lunas **atau** dispensasi aktif **atau** tiket darurat aktif — dicek di server |
| BR-02 | Dispensasi 7 hari wajib alasan + surat; tidak mengubah piutang; tercatat dan tidak bisa dihapus |
| BR-03 | Ledger append-only; koreksi hanya entri pembalik; OTP 6 digit dari `crypto/rand`, TTL ≤5 menit, sekali pakai, hanya untuk kepsek |
| BR-04 | Rapor 35/25/25/15 **konfigurabel & berversi**; nilai esai AI hanya draf; tidak ada ranking; bukan pengganti e-Rapor |
| BR-05 | Lencana hanya label positif yang dikurasi manusia |
| BR-06 | Peer report: setiap laporan masuk BK; tidak ada sanksi otomatis; ambang hanya prioritas; pelapor dilindungi |
| BR-07 | PKL: koordinat dari perangkat, Haversine di server, di luar radius = gagal; `exifVerified` hanya setelah file nyata diperiksa |
| BR-08 | Anti-curang bertingkat: WARN → 3× → LOCK; unlock hanya guru + alasan; tidak ada lock permanen dari klien |
| BR-09 | Deadline per sesi di server; **timer baru berjalan setelah sesi dimulai lewat aksi eksplisit siswa**; perpanjangan hanya lewat dispensasi |
| BR-10 | Tidak ada data contoh/nilai default yang terlihat nyata di jalur produksi |
| BR-11 | Privasi UU PDP: IP/fingerprint ≤90 hari, catatan BK privat, WA ortu tidak tampil ke peran lain, AI tanpa PII |
| BR-12 | WA hanya untuk urgent (absensi, kwitansi, status ujian, surat panggilan); lewat antrean berstatus |
| BR-13 | **Tagihan hanya lahir dari tarif resmi + periode yang dipilih sekolah**, bukan dari seed atau snapshot klien |
| BR-14 | **Tidak ada peringkat orang** (siswa maupun guru). Dampak guru dibahas privat dengan bukti |
| BR-15 | **Setiap halaman harus punya empty state, error state, dan jalan keluar** — tidak ada layar buntu |

---

## 10. Kebutuhan non-fungsional

| Kategori | Target |
|---|---|
| Performa | portal p95 < 500 ms; submit ujian p95 < 300 ms |
| Beban | 1.000 sesi CBT; 5xx < 1% |
| Ketersediaan | 99,5% jam sekolah |
| Keamanan | 0 P0/P1; semua mutasi ber-policy; secret fail-closed |
| Privasi | retensi terdokumentasi; PII tidak ke AI |
| Aksesibilitas | WCAG 2.1 AA dasar, keyboard, kontras, 48px |
| Data | RPO ≤ 15 menit, RTO ≤ 2 jam |
| Biaya | ≤ Rp 600.000/bulan untuk 1 sekolah |
| Observability | request ID, log terstruktur, metrik, alert |
| Kualitas UI | 0 tombol mati; 0 label yang menjanjikan fitur tidak ada; copy konsisten |

---

## 11. Data & migrasi

| Domain | Baca tabel | Tulis tabel | Langkah berikut | Milestone |
|---|---|---|---|---|
| Profil siswa | ✅ | shadow | bekukan blob | M1 |
| Tagihan & ledger | ✅ | shadow | jadi satu-satunya sumber | M2 |
| Presensi | ✅ | shadow | bekukan blob | M4 |
| Bank soal & sesi | ✅ | shadow | bekukan blob | M3 |
| PKL & BKK | ✅ | shadow | bekukan blob | M5 |
| Kelas/jadwal/tahun | ✅ | langsung | — | — |
| Gerbang/inval/jurnal/izin | ✅ | langsung | — | — |
| Akun/MFA/audit | ✅ | langsung | — | — |
| Tugas | ❌ | ❌ | shadow → dual read → cutover | M1 |
| Pelanggaran | ❌ | ❌ | shadow → dual read → cutover | M1 |
| Tarif & tagihan baru | ❌ | ❌ | tabel baru via migrasi | M0 |
| Surat & OTP | ❌ | ❌ | cutover setelah M5 | v1.1 |

Aturan: satu agregat per PR; migrasi baru bernomor & idempoten; jangan edit migrasi applied;
rollback lewat feature flag domain.

---

## 12. Jalur sampai beres

### 12.1 Workstream & kepemilikan

| WS | Fokus | Pemilik | Bergantung pada |
|---|---|---|---|
| WS1 | Data & platform (worker, storage, cutover, CI) | Dev A | M0 |
| WS2 | Keuangan (tarif, tagihan, VA, rekonsiliasi) | Dev A | M0 |
| WS3 | CBT & ujian | Dev B | WS1 (queue/storage) |
| WS4 | Akademik & rapor | Dev B | WS3 (data nilai) |
| WS5 | Ops & keamanan (backup, monitor, IDOR) | Dev A | M0 |
| WS6 | Administrasi, UI & dokumentasi | Dev B | berjalan paralel |

Kalau tim hanya 1 orang: urutan tetap M0 → M6, durasi ×1,8.

### 12.2 Milestone & gate

```
2026                 2027
Des        Jan        Feb        Mar        Apr        Mei
|--M0---|
      |-----M1-----|
                   |--M2--|
                   |--M3--|   (paralel, dev berbeda)
                          |--M4--|
                                 |--M5---|
                                         |---M6---| GA
```

| MS | Nama | Target | Durasi | Gate |
|---|---|---|---|---|
| **M0** | Integritas + fondasi tagihan | 25 Des 2026 | 3 mg | 0 record karangan; tagihan bisa dibuat; endpoint langsung menolak; backup + alert hidup |
| **M1** | Platform + administrasi dasar | 29 Jan 2027 | 5 mg | worker & storage di staging; 2 agregat cutover 0 diff; admin bisa kelola siswa/guru/mapel/sandi/profil sekolah |
| **M2** | Uang nyata | 26 Feb 2027 | 4 mg | 1 bulan staging: tagihan → bayar → ledger, selisih 0; ortu bisa bayar dari UI |
| **M3** | CBT siap ujian nyata | 26 Feb 2027 | 3 mg | 1.000 sesi; 0 kebocoran kunci; 0 cara menambah waktu |
| **M4** | Akademik & rapor | 19 Mar 2027 | 3 mg | nilai bisa dihitung ulang; rapor berversi; rekap presensi ada |
| **M5** | Peran lain, rekap, pembersihan UI | 16 Apr 2027 | 4 mg | E2E 9 peran; IDOR hijau; 0 tombol mati; 0 ranking |
| **M6** | Pilot & GA | 24 Mei 2027 | 5 mg | §1.1 sepuluh syarat terpenuhi |

Semua tanggal target, dievaluasi di setiap gate. **Gagal gate = potong scope, bukan turunkan standar.**

### 12.3 Backlog per milestone

Format `T<ms>.<n>`. Task hanya boleh masuk kalau menutup FR, temuan review, atau gap §18.3.

#### M0 — Integritas + fondasi tagihan (G0)
| ID | Task | Menutup |
|---|---|---|
| T0.1 | Seed demo hanya non-produksi; produksi kosong → onboarding | FR-OPS-03, P0-1 |
| T0.2 | Hapus artefak demo dari logika mutasi | P2-2 |
| T0.3 | Check-in PKL jujur (dua pintu: endpoint + `MergeOwned`) | FR-PKL-02, P0-2 |
| T0.4 | Gatekeeper SPP di server | FR-FIN-07, P1-1 |
| T0.5 | Peer report: target by ID, klaster nyata, BK memutuskan | FR-DSC-03/04, P1-2 |
| T0.6 | Token per-jurnal DUDI | FR-PUB-06, P1-3 |
| T0.7 | OTP `crypto/rand` + Redis + tampil sekali | BR-03, P1-4, B6 |
| T0.8 | Backup harian + restore drill + uptime alert | FR-OPS-01/02 |
| T0.9 | Sinkronkan klaim PETA & production-readiness | P2-4 |
| T0.10 | Test IDOR endpoint yang diperbaiki | G0 |
| T0.11 | Tarif & jenis tagihan (model + UI minimal) | FR-FIN-11, A2 |
| T0.12 | Buat tagihan periode (idempoten, bisa dibatalkan) | FR-FIN-12, A2 |
| T0.13 | Timer ujian mulai saat sesi dimulai, bukan page load | FR-CBT-12, B1 |
| T0.14 | Nav ujian hanya saat ada jadwal; hapus tombol mati | FR-CBT-13, FR-UI-01, B2/B8 |
| T0.15 | Halaman 404 beridentitas | FR-PUB-09, A13 |
| T0.16 | Hapus duplikasi status sistem developer | FR-DEV-03, C5 |
| T0.17 | Checklist copy & kontrol mati | FR-UI-01, B7 |

#### M1 — Platform + administrasi dasar (G1)
| ID | Task | Menutup |
|---|---|---|
| T1.1 | Worker queue Redis: retry, dead-letter, status job | FR-OPS-02 |
| T1.2 | Object storage adapter + presigned upload + migrasi blob | FR-TU-05 |
| T1.3 | Observability: request ID, log, `/metrics`, alert | FR-OPS-02 |
| T1.4 | Cutover agregat **tugas** | P5 |
| T1.5 | Cutover agregat **pelanggaran** | P5 |
| T1.6 | Feature flag per domain + latihan rollback | P5 |
| T1.7 | CI: diff `templ generate`, `govulncheck`, integration | NFR |
| T1.8 | Profil sekolah + kop surat | FR-IDN-05, FR-IDN-13, A10 |
| T1.9 | Edit & nonaktifkan siswa + audit | FR-IDN-08, A3 |
| T1.10 | CRUD profil pendidik (NIP, mapel, wali kelas) | FR-IDN-09, A4 |
| T1.11 | Master jurusan & mata pelajaran | FR-IDN-10, A6 |
| T1.12 | Ganti sandi mandiri + lupa sandi (token sekali pakai) | FR-IDN-11, A5 |
| T1.13 | Onboarding Admin TU terpandu | FR-IDN-12, B9 |

#### M2 — Uang nyata (G2)
| ID | Task | Menutup |
|---|---|---|
| T2.1 | Provider VA + adapter + fake provider | D-03 |
| T2.2 | Intent VA + callback + expired/refund/ganda | FR-FIN-02 |
| T2.3 | Auto-billing tanggal 1 + diskon KIP/beasiswa | FR-FIN-01 |
| T2.4 | Rekonsiliasi harian + alert selisih | FR-FIN-03 |
| T2.5 | UI pembayaran siswa/ortu + instruksi VA | FR-FIN-13, A1 |
| T2.6 | Kwitansi PDF + arsip unduh + QR | FR-FIN-14, FR-TU-06, A9 |
| T2.7 | Ekspor kas & tunggakan | FR-FIN-15, A11 |
| T2.8 | Lengkapi tarif/tagihan: edit, batal, massal | FR-FIN-11/12 |
| T2.9 | Test: bayar ganda, replay, kas bersamaan, nominal negatif, invoice orang lain | G2 |

#### M3 — CBT (G3)
| ID | Task | Menutup |
|---|---|---|
| T3.1 | Autosave + hydrate dari Redis | FR-CBT-03 |
| T3.2 | Deteksi pelanggaran tidak bergantung JS + audit | FR-CBT-05 |
| T3.3 | SSE proctoring + fallback polling | FR-CBT-08 |
| T3.4 | Antrean esai + draf AI + approval guru | FR-CBT-06 |
| T3.5 | Bank soal: tipe, rubrik, versi | FR-CBT-01 |
| T3.6 | Jadwal sesi + token ujian | FR-CBT-10 |
| T3.7 | Load test 300 → 1.000 + optimasi | FR-CBT-11 |
| T3.8 | Edge case deadline, submit ganda, reconnect | BR-09 |

#### M4 — Akademik (G4)
| ID | Task | Menutup |
|---|---|---|
| T4.1 | Rekap nilai reproducible | FR-AKD-05 |
| T4.2 | Rapor 360 konfigurabel + versi + approval | FR-AKD-07, D-05 |
| T4.3 | Ekspor e-Rapor | FR-TU-03 |
| T4.4 | Daily quiz: pool, timer server, attempt unik | FR-AKD-04 |
| T4.5 | Kuesioner sikap + MAD | FR-AKD-06 |
| T4.6 | Rekap presensi + ekspor | FR-AKD-11, A7 |
| T4.7 | Jadwal mingguan siswa & ortu | FR-AKD-12, A7 |
| T4.8 | Validasi kehadiran guru ≥2 pengurus | FR-AKD-13, B5 |

#### M5 — Peran lain, rekap, pembersihan UI (G5)
| ID | Task | Menutup |
|---|---|---|
| T5.1 | Surat panggilan PDF + QR + scoping konseling | FR-DSC-06/07 |
| T5.2 | Riwayat kasus & arsip surat kesiswaan | FR-DSC-08, B10 |
| T5.3 | Riwayat gerbang & keterlambatan piket | FR-PKT-05, B10 |
| T5.4 | Inbox notifikasi in-app | FR-OPS-04, A8 |
| T5.5 | Audit viewer admin & kepsek | FR-OPS-05, FR-DEV-02, A12 |
| T5.6 | Ekspor presensi & pelanggaran | FR-AKD-11, A11 |
| T5.7 | Ringkasan dampak guru privat; hapus ranking | FR-EXE-04, B4/C3 |
| T5.8 | Sembunyikan AI advisor dari v1.0 | FR-EXE-05, C1 |
| T5.9 | Pindahkan Rewind ke flag v1.1; rapikan nav | FR-AKD-10, B3/C2 |
| T5.10 | KPI kepsek dari tabel + e-sign PDF | FR-EXE-01/02 |
| T5.11 | Audit aksesibilitas + perbaikan | NFR |

#### M6 — Pilot (G6)
| ID | Task | Menutup |
|---|---|---|
| T6.1 | Rehearsal staging + restore drill | §1.1 #6 |
| T6.2 | Migrasi data dry-run di salinan produksi | §1.1 #5 |
| T6.3 | Pelatihan operator/guru + manual | §1.1 #7 |
| T6.4 | Pilot 1 jurusan, 4 minggu, data terbatas | §1.1 #1, #9 |
| T6.5 | Runbook insiden + on-call | §1.1 #7 |
| T6.6 | Audit gap register: semua baris selesai/ditunda | §1.1 #10 |
| T6.7 | Keputusan GA + checklist rilis | §1.1 semua |

### 12.4 Critical path

```
M0 ──▶ M1 (platform + admin) ──▶ M2 (uang) ──▶ M6
        └──▶ M3 (CBT) ──▶ M4 (rapor) ──▶ M5 ──▶ M6
```

- **Jalur kritis:** M0 → M1 → M2 → M6. T0.1 tanpa T0.11/T0.12 = keuangan mati.
- **Paralel aman:** M2 dan M3 (developer berbeda, tabel berbeda).
- **Tidak boleh paralel:** M4 sebelum M3 selesai.
- **Kalau waktu mepet:** potong M5 (rekap lanjutan, a11y sebagian) — jangan potong M0/M1/M2.

### 12.5 Kapasitas & estimasi

| MS | Dev-days | Isi |
|---|---|---|
| M0 | 26 | integritas + tarif/tagihan + perbaikan UI |
| M1 | 44 | worker/storage/cutover/CI + administrasi dasar |
| M2 | 38 | VA, billing, bayar, PDF, ekspor |
| M3 | 26 | autosave/SSE/load test |
| M4 | 25 | rapor, rekap, jadwal |
| M5 | 34 | rekap, inbox, audit, pembersihan |
| M6 | 24 | pilot & dokumentasi |
| **Total** | **217** | +15% buffer ≈ **250 dev-days** |

250 dev-days ≈ 2 developer × 25 minggu efektif. Satu developer ≈ 45 minggu.
Target 24 Mei 2027 memakai 2 developer; bila 1 orang, target bergeser ke Q4 2027.

---

## 13. Definition of Done

### 13.1 Per item
1. Data dari tabel/domain — bukan key blob baru.
2. Otorisasi & aturan bisnis dicek di server.
3. Audit: aktor, waktu, alasan.
4. Idempoten; aksi destruktif berkonfirmasi.
5. Error & empty state jelas; **tidak ada sukses palsu**.
6. Test: unit + integrasi; E2E bila menyentuh uang/ujian.
7. Tidak ada data demo/nilai default karangan.
8. Tidak menambah dependency tanpa alasan.
9. **Tidak ada tombol mati, label kosong, atau copy campur bahasa.**
10. `go vet ./...` + `go test ./...` hijau.
11. Tracker §15 & gap register §18.3 diperbarui.

### 13.2 Checklist rilis
`go vet` ✅ · `go test` ✅ · `templ generate` tanpa diff · migrasi di DB kosong & berisi ✅ ·
`govulncheck` bersih · backup terbaru teruji restore · `/api/health` 200 · smoke E2E 9 peran ·
0 P0/P1 · 0 gap terbuka · runbook diperbarui · rollback diuji.

---

## 14. Register risiko

| Risiko | Pemicu | Mitigasi |
|---|---|---|
| T0.1 mematikan tagihan | tidak ada tagihan setelah seed mati | T0.11/T0.12 wajib di M0 yang sama |
| Scope creep | task tanpa FR/gap | §17 change control |
| Gate dilewati karena deadline | tanggal mepet | potong scope, bukan gate |
| Provider VA/WA terlambat | belum ada kontrak saat M2 | fake provider; adapter; D-03/D-04 |
| Data lama kotor saat backfill | diff > 0 saat dual read | comparator, laporan, uji salinan |
| Load CBT gagal | p95 naik / 5xx > 1% | load test awal M3, pooling, polling fallback |
| Insiden integritas saat pilot | record tanpa input nyata | M0 + test langsung + audit mingguan |
| Kehilangan data | backup tak teruji | T0.8 + drill M6 |
| Developer tunggal | kapasitas | timeline ×1,8; potong M5 |
| Kebocoran PII | AI menerima teks siswa | BR-11, anonimisasi; AI advisor ditunda |
| Ranking merusak budaya | tabel peringkat guru | BR-14, T5.7 |

---

## 15. Progress tracker (hidupkan setiap minggu)

| MS | Status | Mulai | Target | Gate | Bukti |
|---|---|---|---|---|---|
| M0 | ⬜ | 7 Des 2026 | 25 Des 2026 | G0 | — |
| M1 | ⬜ | 28 Des 2026 | 29 Jan 2027 | G1 | — |
| M2 | ⬜ | 1 Feb 2027 | 26 Feb 2027 | G2 | — |
| M3 | ⬜ | 1 Feb 2027 | 26 Feb 2027 | G3 | — |
| M4 | ⬜ | 1 Mar 2027 | 19 Mar 2027 | G4 | — |
| M5 | ⬜ | 22 Mar 2027 | 16 Apr 2027 | G5 | — |
| M6 | ⬜ | 19 Apr 2027 | 24 Mei 2027 | G6 | — |

Status hanya naik kalau bukti gate ada di kolom terakhir. Jangan tandai ✅ karena "hampir selesai".

---

## 16. Keputusan terbuka

| ID | Keputusan | Default bila tidak dijawab | Dibutuhkan sebelum |
|---|---|---|---|
| D-01 | Palet: SFS vs navy V3 | **SFS** | sekarang |
| D-02 | Peran yayasan | tidak ada di v1.0 | M5 |
| D-03 | Provider VA | yang punya sandbox + rekonsiliasi | 11 Jan 2027 |
| D-04 | Provider WA | yang punya webhook + status kirim | 11 Jan 2027 |
| D-05 | Formula rapor | 35/25/25/15 konfigurabel | 22 Feb 2027 |
| D-06 | Peer report | BK memutuskan | M0 |
| D-07 | Retensi log teknis | 90 hari | M6 |
| D-08 | Hosting | VPS untuk pilot | M6 |
| D-09 | Audio Rewind | dibuat sendiri | v1.1 |
| D-10 | Cakupan pilot | 1 jurusan, data terbatas | M6 |
| D-11 | Ranking guru | **dihapus**, ganti ringkasan privat | M5 |
| D-12 | AI advisor | **v1.1**, disembunyikan di v1.0 | M5 |
| D-13 | Jenis tagihan v1.0 | SPP + PKL + UKK; seragam v1.1 | M0 |

---

## 17. Change control

1. Ide/celah baru **tidak** langsung dikerjakan. Tambahkan baris di §18.3.
2. Masuk milestone hanya jika: menutup FR, menutup P0/P1, atau memenuhi gate.
3. Mengubah ruang lingkup = naikkan versi PRD + catat di §15.
4. Tidak ada penambahan scope di tengah milestone yang sedang berjalan.
5. Gate gagal tidak boleh dilewati; scope dipotong.
6. Satu PR = satu task ID; PR wajib menyebut ID itu.
7. **Setiap baris gap register harus berstatus selesai atau ditunda dengan keputusan** —
   tidak boleh kosong saat gate.

---

## 18. Lampiran

### 18.1 Keputusan atas blueprint V3

| Bagian | Keputusan |
|---|---|
| 10 akar masalah, 7 pilar | diadopsi (§3, §5) |
| 8 peran | dikoreksi jadi 9 |
| Go 1.23 + Fiber/Chi | ditolak — repo Go 1.26 + stdlib |
| Tailwind/DaisyUI/Preline | ditolak — tanpa build step |
| Palet navy/gold + Plus Jakarta | ditolak — SFS skin terkunci |
| `internal/modules/*`, sqlc | ditolak — struktur repo |
| "38 tabel" | dikoreksi — 75 tabel |
| Lock permanen 1,5 dtk, obfuskasi font, honeypot | ditolak — BR-08 |
| Peer report ≥10 laporan/3 klaster | diubah — BR-06 |
| Rapor 35/25/25/15 tetap | diubah jadi konfigurabel — BR-04 |
| Gatekeeper server, timer server, ledger, worker, storage | diadopsi |
| Roadmap 12 minggu | diganti §12 |
| Multi-subdomain | ditolak |
| Ranking guru & siswa | ditolak — BR-14 |

### 18.2 Dokumen terkait

| Dokumen | Peran |
|---|---|
| `AGENTS.md` | aturan kerja & gaya visual |
| `docs/review-2026-12-05.md` | bukti temuan P0–P2 |
| `docs/PETA-PROYEK.md` | peta teknis & status ringkas |
| `docs/production-readiness.md` | blocker teknis & checklist deploy |
| `docs/master-plan-2026-11-23.md` | rincian fase A–I dan matriks kepemilikan data |
| `docs/pelajaran/` | catatan bug nyata |

### 18.3 Gap register — 28 celah, semuanya punya pemilik

Status: `v1.0` = dikerjakan sebelum GA · `v1.1` = setelah GA · `hapus` = dihapus dari produk.
Setiap baris wajib punya FR dan milestone; T6.6 mengaudit tabel ini.

| # | Celah / kejanggalan | FR | Milestone | Keputusan |
|---|---|---|---|---|
| A1 | Tidak ada UI pembayaran SPP | FR-FIN-13 | M2 | v1.0 — instruksi VA + salin + status |
| A2 | Tidak ada tarif & pembuatan tagihan | FR-FIN-11, FR-FIN-12 | M0 (minimal), M2 (lengkap) | v1.0 — wajib sebelum seed demo mati |
| A3 | Tidak bisa edit/hapus siswa | FR-IDN-08 | M1 | v1.0 — nonaktifkan, bukan hapus permanen |
| A4 | Tidak ada profil pendidik (NIP/mapel) | FR-IDN-09 | M1 | v1.0 |
| A5 | Tidak ada ganti/lupa sandi mandiri | FR-IDN-11 | M1 | v1.0 — token sekali pakai |
| A6 | Tidak ada master jurusan & mapel | FR-IDN-10 | M1 | v1.0 |
| A7 | Tidak ada rekap presensi & jadwal | FR-AKD-11, FR-AKD-12 | M4 | v1.0 |
| A8 | Tidak ada inbox notifikasi | FR-OPS-04 | M5 | v1.0 |
| A9 | Tidak ada arsip/unduh kwitansi & surat | FR-FIN-14, FR-TU-06 | M2, M5 | v1.0 |
| A10 | Tidak ada pengaturan profil sekolah | FR-IDN-13 | M1 | v1.0 |
| A11 | Ekspor hanya e-Rapor | FR-FIN-15, FR-AKD-11 | M2, M5 | v1.0 |
| A12 | Tidak ada audit viewer | FR-OPS-05, FR-DEV-02 | M5 | v1.0 |
| A13 | 404 polos | FR-PUB-09 | M0 | v1.0 |
| B1 | Ujian mulai otomatis saat halaman dibuka | FR-CBT-12, BR-09 | M0 | v1.0 — mulai setelah layar penuh |
| B2 | Nav ujian selalu tampil | FR-CBT-13 | M0 | v1.0 |
| B3 | Rewind menempati nav utama | FR-AKD-10 | M5 | v1.1 — pindah ke flag |
| B4 | Peringkat kinerja guru | FR-EXE-04, BR-14 | M5 | hapus — ganti ringkasan privat |
| B5 | Validasi guru oleh 1 pengurus | FR-AKD-13 | M4 | v1.0 — minimal 2 pengurus, bukan dasar kinerja |
| B6 | OTP ditampilkan ulang | FR-EXE-03, BR-03 | M0 | v1.0 — tampil sekali saat terbit |
| B7 | Copy janggal / campur bahasa | FR-UI-01 | M0 | v1.0 — audit copy |
| B8 | Tombol mati | FR-UI-01 | M0 | v1.0 — hapus |
| B9 | Jebakan bootstrap Admin TU | FR-IDN-12 | M1 | v1.0 — onboarding terpandu |
| B10 | Piket/kesiswaan hanya form input | FR-PKT-05, FR-DSC-08 | M5 | v1.0 — riwayat & rekap |
| C1 | AI advisor sebelum data bersih | FR-EXE-05 | M5 | v1.1 — sembunyikan di v1.0 |
| C2 | Rewind di v1.0 | FR-AKD-10 | M5 | v1.1 |
| C3 | Ranking guru | FR-EXE-04 | M5 | hapus |
| C4 | Lencana sebelum rapor reproducible | FR-AKD-08 | v1.1 | v1.1 |
| C5 | Duplikasi halaman status sistem | FR-DEV-03 | M0 | hapus |

**Rekap:** 21 celah dikerjakan di v1.0 · 4 ditunda ke v1.1 · 3 dihapus.
Tidak ada baris tanpa FR, milestone, atau keputusan.
