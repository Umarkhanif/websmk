# PRD WESMK v3.2 — Jalur Sampai Beres

**Versi:** 3.2 (menggantikan v3.1)
**Tanggal:** 5 Desember 2026
**Status:** aktif — satu-satunya acuan produk & urutan kerja
**Target GA:** 19 Juli 2027 (1 sekolah, data nyata, 1 semester)
**Basis kode:** `main` @ 7 Des 2026 — ±24.300 baris Go (tanpa `*_templ.go` & test), ±7.300 baris templ, 31 migrasi, 96 file test (status §8/§15 diverifikasi ulang; lihat catatan §15)
**Dokumen pendamping:** [`review-2026-12-05.md`](review-2026-12-05.md), [`PETA-PROYEK.md`](PETA-PROYEK.md)

> **Aturan pakai:** dokumen ini menjawab tiga hal — *apa yang dibangun*, *kapan dianggap selesai*,
> dan *apa yang dikerjakan minggu ini*. Setiap ide/celah harus punya baris di §18.3 (gap register)
> atau §18.4 (mock register), atau ditolak. Konflik stack/gaya visual: `AGENTS.md` menang.

### Perubahan v2.1 → v2.2

| Hal | v2.1 | v2.2 |
|---|---|---|
| Pilar unggulan | diasumsikan jalan | **15 fitur mock** terdaftar di §18.4, semua diputuskan |
| Penilaian guru | FR-EXE-04 saja | **7 FR baru** (FR-TCH) + engine dari data nyata, tanpa peringkat |
| Report bullying | FR-DSC-03/04 | **12 FR baru** (FR-BLY) + alur penanganan & perlindungan pelapor |
| Deteksi jam kosong | dianggap ✅ | diakui mock (`cls-1`), dibangun ulang di M4 |
| Kebutuhan fungsional | 102 FR | **123 FR** (21 baru) |
| Target GA | 24 Mei 2027 | **28 Juni 2027** |

### Perubahan v2.2 → v2.3

| Hal | v2.2 | v2.3 |
|---|---|---|
| Keterhubungan fitur/data/UI | implisit | **§11.1–11.4**: rantai nilai, matriks dampak, kontrak antar-fitur |
| Kebutuhan fungsional | 123 FR | **125 FR** (FR-OPS-06, FR-UI-03) |
| Mock register | 15 | **16** (presensi default HADIR) |
| Task M0 | 18 | **19** (hapus status default palsu) |
| Syarat GA | 11 | **12** (rantai lintas fitur terbukti) |

### Perubahan v2.3 → v3.0

| Hal | v2.3 | v3.0 |
|---|---|---|
| Kedalaman rencana | FR satu baris | **§19: 15 spesifikasi fitur** — alur, state, validasi, kasus tepi, acceptance |
| Konsistensi | belum diaudit | **13 temuan** diperbaiki (RPO, bobot rapor, durasi ujian, SLA, dll.) |
| Target GA | 11 Jun 2027 | **28 Jun 2027** — 286 dev-days tidak muat di 26,5 minggu |
| Syarat mulai task | FR ada | FR + spec §19 + acceptance |

### Perubahan v3.0 → v3.1

| Hal | v3.0 | v3.1 |
|---|---|---|
| Traceability | belum diaudit | **§20**: route, nav, dan 75 tabel diperiksa terhadap FR |
| Celah ditemukan | — | **14 temuan**, 10 FR baru, 2 mock baru |
| Kebutuhan fungsional | 125 FR | **134 FR** |
| Mock register | 16 | **18** (roadmap biaya, consent WA) |
| Task | 78 | **90** |
| Target GA | 28 Jun 2027 | **19 Jul 2027** (+3 minggu) |

### Perubahan v3.1 → v3.2

| Hal | v3.1 | v3.2 |
|---|---|---|
| Klaim cakupan spec | "semua P0/P1" | **8 FR P0/P1 ternyata belum**; ditambah 3 spec |
| Tabel | "0 tanpa pemilik" | **11 tabel mati ditemukan**; 5 dipakai v1.0, 6 di-drop |
| Matriks izin | tidak ada | **§21**: 20 resource × 9 peran |
| Uji & cutover | tersebar | **§22**: piramida uji, cutover, rollback, hypercare |
| Task | 90 | **91** (drop tabel mati) |

---

## 1. Definisi "BERES"

Selesai berarti satu sekolah menjalankan **satu semester penuh dengan data nyata**, tanpa
developer ikut campur.

### 1.1 Dua belas syarat GA

| # | Syarat | Bukti |
|---|---|---|
| 1 | 9 peran dipakai harian | log login & aksi 30 hari |
| 2 | Uang tertutup ujung ke ujung | tagihan dibuat sekolah → dibayar → ledger; selisih 0 |
| 3 | Ujian tidak bisa dicurangi lewat klien | 0 endpoint menerima waktu/kunci/status dari browser; 1.000 sesi |
| 4 | Nilai bisa dipertanggungjawabkan | rapor dihitung ulang dari sumber; versi tersimpan |
| 5 | Tidak ada data karangan | 0 record tanpa input nyata |
| 6 | Bisa dipulihkan | backup + restore drill; RPO ≤ 15 menit, RTO ≤ 2 jam |
| 7 | Bisa dioperasikan tanpa developer | runbook deploy/rollback/insiden |
| 8 | Aman | 0 P0/P1; IDOR 9 peran hijau; `govulncheck` bersih |
| 9 | Stabil | 30 hari pilot tanpa insiden integritas & downtime > 30 menit |
| 10 | Tidak ada celah tanpa pemilik | semua baris §18.3 selesai/ditunda dengan keputusan |
| 11 | **Tidak ada fitur mock yang tampil sebagai nyata** | semua baris §18.4 selesai, disembunyikan, atau dihapus |
| 12 | **Setiap rantai lintas fitur terbukti** | uji §11.3: aksi di satu layar mengubah data & layar lain sesuai kontrak |

### 1.2 Yang **tidak** termasuk syarat beres

Ranking (siswa/guru), Rewind, AI narasi rapor, AI advisor, AI empathy, PWA, Dapodik otomatis,
multi-sekolah, aplikasi native, BKK lanjutan, QR gerbang.

---

## 2. Ringkasan produk & status

WESMK adalah ERP SMK: kehadiran, nilai & ujian, SPP, PKL, kesiswaan, surat-menyurat, dan
administrasi TU, dengan 9 peran dan scoping data per peran.

| Aspek | Status 7 Des 2026 (diverifikasi ulang terhadap kode) |
|---|---|
| UI 9 peran | ✅ lengkap; sebagian celah operasional M1–M5 tersisa (§18.3) |
| Auth, sesi, MFA, scoping | 🔶 teruji; escalation Admin TU → `headmaster`/`developer` ditutup 10 Des (`mayGrantRole`, `canManageAccount`) |
| Nilai & ujian di server | ✅ kunci jawaban tidak ke siswa maupun ke kepala sekolah (redaksi 10 Des); deadline server (`handleStartExam`) |
| Keuangan | 🔶 tagihan periode + kas tunai + kwitansi PDF/QR + rekonsiliasi jalan; UI bayar + intent ada tetapi provider VA masih sandbox `fake`, provider nyata belum |
| Administrasi | ✅ profil sekolah, pendidik, mapel, edit/nonaktif siswa, ganti/lupa sandi, onboarding terpandu, lifecycle akun (audit+alasan) jalan |
| **Pilar unggulan** | 🔶 Fase 0 ditutup (PKL jujur, peer report by-ID, OTP `crypto/rand`); engine dampak guru & alur bullying sudah ada di kode, **gate E2E/multi-peran M5 belum** (§15) |
| Sumber data | 🔶 blob `app_state` + 5 domain dual-read; **cutover tugas & pelanggaran** belum (§11.5) |
| Integritas data | 🔶 artefak demo, seed produksi, & ID pelanggaran ditutup (M0/Fase 0); **analisis AI karangan & baseline indeks 8/1 baru ditutup 10 Des** (MK-19/MK-20) |
| Operasional | 🔶 backup/restore/uptime **script** ada, worker retry+dead-letter, observability (request ID+metrics), consent WA; **cron/penjadwalan, alert/paging & antrean penuh** belum |
| **Layak data nyata** | 🟡 M0 tuntas (gate G0 lewat); M1 berjalan menuju data nyata |

---

## 3. Masalah → hasil yang dijanjikan

| # | Masalah | Hasil | Diukur lewat |
|---|---|---|---|
| M1 | Ujian tidak bisa dipercaya | waktu & kunci di server; pengawas melihat; siswa tidak bisa unlock | 0 kebocoran, 0 manipulasi |
| M2 | Uang bocor & menagih menyakitkan | tagihan dibuat sekolah, dibayar, tercatat, direkonsiliasi | selisih 0 |
| M3 | Administrasi guru menyita waktu | absensi, jurnal, koreksi, rekap < 10 menit/kelas | waktu isi jurnal |
| M4 | Disiplin & data siswa tidak jujur | laporan bullying ditangani nyata; tidak ada ranking | 100% laporan punya tindak lanjut |
| M5 | Orang tua buta progres 3 tahun | portal wali jelas, biaya tidak mengejutkan | ≥60% wali buka/bulan |

---

## 4. Pengguna

**9 peran** (bukan 8 seperti blueprint V3).

| Peran | Login | Portal | Catatan |
|---|---|---|---|
| Siswa | NISN + sandi | `/student/{tab}` | ketua/sekretaris, alumni, PKL |
| Orang tua | magic link WA | `/parent/{tab}` | 1 akun 1 anak (multi-anak v1.1) |
| Guru | NIP + sandi | `/teacher/{tab}` | mapel, pengawas, wali kelas, PKL |
| Kesiswaan/BK | sandi | `/discipline/{tab}` | pemegang berkas kasus & konseling |
| Piket | sandi | `/piket/{tab}` | radar, inval, gerbang |
| Bendahara | sandi + MFA | `/treasurer/{tab}` | PIN kas |
| Admin TU | sandi + MFA | `/admin/{tab}` | master data, berkas, surat |
| Kepala sekolah | sandi + MFA | `/headmaster/{tab}` | KPI, approval, e-sign |
| Developer | sandi + MFA | `/developer/{tab}` | bug report, audit |

Yayasan bukan peran v1.0 (D-02). Publik: `/`, `/login`, `/login/mfa`, `/verify/{hash}`,
`/pkl/approve/{token}`, `/contact`.

---

## 5. Prinsip

| ID | Prinsip | Konsekuensi |
|---|---|---|
| P1 | Server pemegang kebenaran | waktu, skor, saldo, kunci, PIN, OTP tidak dari klien |
| P2 | Jangan mengarang data | tidak ada koordinat/cluster/foto/nama cadangan |
| P3 | Tidak ada hukuman otomatis | AI & ambang angka tidak menjatuhkan sanksi. Satu pengecualian tertulis: tap gerbang terlambat membuat pelanggaran berpoin (FR-DSC-02) — poinnya dari tata tertib, bukan dari AI |
| P4 | Minimisasi data publik | `/verify` hanya menjawab kode |
| P5 | Satu sumber kebenaran per agregat | blob **atau** tabel |
| P6 | Aksesibilitas bukan tambahan | AA, fokus, 48px, keyboard |
| P7 | Kalau tidak bisa di-backup & dipantau, belum selesai | backup, health, alert |
| P8 | Tidak ada UI palsu | tidak ada tombol mati, label kosong, atau angka mock |
| P9 | **Tidak ada penilaian orang tanpa bukti & hak jawab** | berlaku untuk siswa dan guru |

---

## 6. Ruang lingkup

### 6.1 v1.0 — GA (19 Juli 2027)

Integritas + fondasi tagihan (M0), platform + administrasi (M1), keuangan penuh (M2), CBT (M3),
akademik + deteksi jam kosong + timer kuis server (M4), peran lain + **penilaian guru nyata**
+ **alur bullying nyata** + rekap (M5), pilot (M6).

### 6.2 v1.1

Rewind, AI advisor, AI empathy, lencana "Si Paling", multi-anak, PWA, QR gerbang, refleksi
"Bekal Ilmu", e-Rapor dua arah, Dapodik otomatis, BKK lanjutan.

### 6.3 Tidak dikerjakan v1.0

| Area | Alasan | Status |
|---|---|---|
| Ranking siswa/guru | merusak tujuan produk (BR-14) | tidak pernah |
| PPDB/SPMB | alur penerimaan murid baru di luar ERP semester | evaluasi v1.1 |
| Perpustakaan | tidak dipakai pada pilot 1 jurusan | evaluasi v2 |
| Inventaris/sarana | butuh data aset yang belum ada | evaluasi v2 |
| UKS | bukan inti akademik | evaluasi v2 |
| Ekstrakurikuler | belum ada data pembina/nilai ekskul | evaluasi v2 |
| Pengumuman | belum ada kebutuhan yang disepakati | evaluasi v1.1 |
| LMS/video | di luar batas stack & fokus | tidak pernah |
| Email gateway | WA sudah jadi kanal utama | tidak v1.0 |
| Aplikasi native | web responsif cukup | tidak v1.0 |
| Multi-sekolah | 1 sekolah per instance | tidak v1.0 |
| Chatbot siswa | risiko konten & privasi | tidak v1.0 |
| Denda/cicilan terjadwal | kebijakan sekolah belum ada | evaluasi v1.1 |
| Marketplace, fitur sosial | bukan produk sekolah | tidak pernah |

---

## 7. Arsitektur & batasan terkunci

| Lapisan | Dipakai | Ditolak dari blueprint V3 |
|---|---|---|
| Bahasa | Go 1.26 | Go 1.23 |
| Router | `net/http` ServeMux | Fiber/Chi |
| UI | templ + HTMX 2 + Alpine | React/Vue/Tailwind/DaisyUI |
| CSS | `internal/ui/assets/*.css` tangan | Tailwind |
| Data | pgx v5 + SQL manual | sqlc/GORM |
| Struktur | `internal/{domain,store,state,httpapi,ui}` | `internal/modules/*` |
| Desain | SFS skin (crimson/amber/teal, Poppins/PT Serif) | navy/gold, Plus Jakarta |
| Sesi | Redis 8 jam, Lax + CSRF | 12 jam, Strict |

Diadopsi: gatekeeper server, ledger append-only, timer server, proctoring, worker, storage,
"Bekal Ilmu"/Rewind sebagai tujuan (bukan arsitektur).

---

## 8. Kebutuhan fungsional

Legenda: ✅ jalan & teruji · 🔶 sebagian · ⬜ belum. **P0** wajib sebelum data nyata,
**P1** wajib GA, **P2** v1.1.

✅ berarti ada implementasi di kode + unit/integrasi hijau. ✅ **bukan** bukti lulus gate
milestone (§12.2); status gate tetap ditentukan §15.

### 8.1 Publik & auth
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-PUB-01 | Landing publik, responsif, tanpa data siswa | P1 | ✅ |
| FR-PUB-02 | Login kredensial + rate limit | P0 | ✅ |
| FR-PUB-03 | MFA wajib 4 peran | P0 | ✅ |
| FR-PUB-04 | Magic link ortu sekali pakai | P0 | ✅ |
| FR-PUB-05 | `/verify` HMAC, tanpa daftar | P0 | ✅ |
| FR-PUB-06 | Approval jurnal DUDI token per-jurnal | P0 | ✅ |
| FR-PUB-07 | Satu sesi aktif per akun | P1 | ✅ |
| FR-PUB-08 | `/security`: TOTP, recovery, sesi, riwayat | P1 | ✅ |
| FR-PUB-09 | 404 beridentitas | P2 | ✅ |
| FR-PUB-10 | Kebijakan privasi, syarat layanan, consent wali (halaman `/privacy`) | P0 | ✅ |

### 8.2 Identitas & master data
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-IDN-01 | Onboarding siswa + akun + wali satu transaksi | P0 | ✅ |
| FR-IDN-02 | Satu wali beberapa anak (selector anak di portal ortu) | P2 | ✅ |
| FR-IDN-03 | Tahun aktif tunggal, kelas, jadwal | P0 | ✅ |
| FR-IDN-04 | Rollover + audit | P1 | ✅ |
| FR-IDN-05 | Profil sekolah + tarif SPP | P0 | ✅ |
| FR-IDN-06 | Impor CSV + laporan gagal (form impor + buat akun) | P2 | ✅ |
| FR-IDN-07 | Ubah peran akun + audit | P2 | ✅ |
| FR-IDN-08 | Edit & nonaktifkan siswa + audit | P0 | ✅ |
| FR-IDN-09 | CRUD profil pendidik (NIP, mapel, wali) | P0 | ✅ |
| FR-IDN-10 | Master jurusan & mapel | P0 | ✅ |
| FR-IDN-11 | Ganti sandi mandiri + lupa sandi | P0 | ✅ |
| FR-IDN-12 | Onboarding Admin TU terpandu | P1 | ✅ |
| FR-IDN-13 | Profil sekolah untuk kop surat | P1 | ✅ |
| FR-IDN-14 | Admin TU kelola akun: buat, reset sandi, reset MFA, nonaktifkan, cabut sesi + audit + alasan | P0 | ✅ |
| FR-IDN-15 | Lupa sandi mandiri via OTP WhatsApp 5 menit, sekali pakai, tanpa enumerasi akun | P0 | ✅ |

### 8.3 Keuangan
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-FIN-01 | Tagihan bulanan otomatis + diskon | P1 | ✅ |
| FR-FIN-02 | VA: intent + callback HMAC + idempoten | P0 | 🔶 intent/callback/idempoten jalan; provider masih `payments.Fake` (tidak memindahkan uang) |
| FR-FIN-03 | Rekonsiliasi harian + alert | P1 | ✅ |
| FR-FIN-04 | Kas tunai PIN + kwitansi | P0 | ✅ |
| FR-FIN-05 | Ledger append-only + reversal OTP | P0 | ✅ |
| FR-FIN-06 | Dispensasi 7 hari + tiket darurat | P0 | ✅ |
| FR-FIN-07 | Gatekeeper SPP di server | P0 | ✅ |
| FR-FIN-08 | Reminder WA H-3..H+7 | P2 | ✅ |
| FR-FIN-09 | Laporan kas/tunggakan | P1 | ✅ |
| FR-FIN-10 | Refund/void via entri pembalik | P1 | ✅ |
| FR-FIN-11 | Tarif & jenis tagihan | P0 | ✅ |
| FR-FIN-12 | Buat tagihan periode | P0 | ✅ |
| FR-FIN-13 | UI bayar siswa/ortu + instruksi VA | P0 | 🔶 UI + intent jalan; VA nyata belum (lihat FR-FIN-02) |
| FR-FIN-14 | Arsip kwitansi + PDF ber-QR | P1 | ✅ |
| FR-FIN-15 | Ekspor kas & tunggakan | P1 | ✅ |
| FR-FIN-16 | Beasiswa & potongan: jenis, persen, periode; mengubah tagihan belum dibayar + audit | P1 | ✅ |
| FR-FIN-17 | Roadmap biaya 3 tahun + pengeluaran alat praktik dari data (empty state bila tarif belum ada) | P1 | ✅ |

### 8.4 CBT
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-CBT-01 | Bank soal + rubrik; kunci di server | P0 | ✅ |
| FR-CBT-02 | Deadline server, submit idempoten | P0 | ✅ |
| FR-CBT-03 | Autosave + hydrate | P1 | ✅ |
| FR-CBT-04 | WARN→LOCK, unlock guru + audit (token unlock + audit) | P0 | ✅ |
| FR-CBT-05 | Deteksi tidak bergantung JS (heartbeat server-side, timeout terdeteksi tanpa JS) | P0 | ✅ |
| FR-CBT-06 | Esai: antrean guru, AI draf (opsional), manusia final | P0 | ✅ |
| FR-CBT-07 | "Bekal Ilmu" tanpa bocor soal (materi pendukung di portal siswa) | P2 | ✅ |
| FR-CBT-08 | Proctoring polling 5 detik (SSE belum) | P1 | 🔶 polling jalan; SSE belum ada di kode |
| FR-CBT-09 | Variabel dinamis per siswa (substitusi deterministik di kiosk) | P2 | ✅ |
| FR-CBT-10 | Token ujian 6 karakter (kode join tampil di kiosk) | P2 | ✅ |
| FR-CBT-11 | Uji beban 1.000 sesi | P0 | 🔶 test sudah login per akun + mengukur exam start (p95); belum dijalankan pada 1.000 sesi karena butuh staging |
| FR-CBT-12 | Timer mulai saat sesi dimulai | P0 | ✅ |
| FR-CBT-13 | Menu ujian hanya saat ada jadwal | P1 | ✅ |
| FR-CBT-14 | Ujian susulan/remedial: jadwal baru, alasan, batas, kebijakan nilai dipakai (form guru) | P1 | ✅ |

### 8.5 Akademik
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-AKD-01 | Presensi per kelas/tanggal | P0 | ✅ |
| FR-AKD-02 | Izin/sakit ortu | P0 | ✅ |
| FR-AKD-03 | Jurnal per slot | P0 | ✅ |
| FR-AKD-04 | Daily quiz: pool (bank soal), attempt unik di server | P1 | ✅ |
| FR-AKD-05 | Rekap nilai reproducible (kartu portal siswa + hash reproduksi) | P1 | ✅ |
| FR-AKD-06 | Kuesioner sikap + MAD (form guru + hitung MAD) | P2 | ✅ |
| FR-AKD-07 | Rapor 360 + versi (halaman /admin/rapor, hash reproduksi) | P1 | ✅ versi + hash reproducible; bobot per tahun bisa diubah Admin TU (validasi total 100) |
| FR-AKD-08 | Lencana "Si Paling" (**statis — disembunyikan, tidak dirender**) | P2 | ✅ |
| FR-AKD-09 | Radar keluh anak anonim di portal ortu (dari refleksi nyata) | P2 | ✅ |
| FR-AKD-10 | Rewind (kartu riwayat ujian & kuis di portal siswa) | P2 | ✅ |
| FR-AKD-11 | Rekap presensi + ekspor | P1 | ✅ |
| FR-AKD-12 | Jadwal mingguan siswa/ortu | P1 | ✅ |
| FR-AKD-13 | Validasi kehadiran guru ≥2 pengurus (persetujuan jurnal) | P1 | ✅ |
| FR-AKD-14 | **Timer per soal kuis divalidasi server**, bukan JS | P1 | ✅ |

### 8.6 Kesiswaan & BK
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-DSC-01 | Pasal + pelanggaran + poin | P0 | ✅ |
| FR-DSC-02 | Auto-trigger gerbang & alpa | P1 | ✅ |
| FR-DSC-03 | Laporan anonim masuk BK (escrow → antrean disiplin) | P0 | ✅ |
| FR-DSC-04 | BK memutuskan valid/tidak + alasan | P0 | ✅ |
| FR-DSC-05 | Konseling + indeks transformasi (dihitung dari data konseling) | P2 | ✅ |
| FR-DSC-06 | Surat panggilan PDF + QR | P1 | ✅ |
| FR-DSC-07 | Catatan konseling hanya BK (kepsek lihat sesi, bukan isi catatan) | P0 | ✅ |
| FR-DSC-08 | Riwayat kasus & arsip surat | P1 | ✅ |

### 8.7 Piket
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-PKT-01 | **Radar kelas kosong dihitung dari jadwal + jurnal + waktu** | P1 | ✅ |
| FR-PKT-02 | Penugasan inval + poin | P1 | ✅ |
| FR-PKT-03 | Log gerbang tervalidasi NISN (pass code HMAC) | P1 | ✅ |
| FR-PKT-04 | Alert otomatis 15 menit (worker sweep, log + WESMK_ALERT_PHONE) | P2 | ✅ |
| FR-PKT-05 | Riwayat keterlambatan & izin keluar | P1 | ✅ |

### 8.8 PKL, BKK, karier
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-PKL-01 | Mitra DUDI di tabel (migrasi 031) + geofence server | P1 | ✅ |
| FR-PKL-02 | Check-in server-validated | P0 | ✅ |
| FR-PKL-03 | Jurnal + foto (ID bukti) + approval DUDI | P1 | ✅ |
| FR-PKL-04 | BKK lowongan + lamaran | P2 | ✅ |
| FR-PKL-05 | Tracer study BMW | P2 | 🔶 pilihan BMW + konsultasi karier ada; survei tracer study (`tracer_studies`) belum dipakai |
| FR-PKL-06 | Konsultasi karier ortu–BK | P2 | ✅ |

### 8.9 Admin TU, surat, Dapodik
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-TU-01 | Verifikasi berkas + alasan | P0 | ✅ |
| FR-TU-02 | Surat resmi: nomor, PDF, QR | P1 | ✅ |
| FR-TU-03 | Ekspor e-Rapor + impor Excel (xlsx) | P2 | ✅ |
| FR-TU-04 | Dapodik impor roster (Excel) + laporan | P2 | ✅ |
| FR-TU-05 | Object storage S3/R2 | P2 | ✅ |
| FR-TU-06 | Arsip surat + unduh PDF | P1 | ✅ |

### 8.10 Eksekutif, developer, ops
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-EXE-01 | KPI dari tabel (jumlah guru dari ListUsers, fallback blob) | P1 | ✅ |
| FR-EXE-02 | E-sign hash + HMAC + PDF | P1 | 🔶 hash + HMAC + audit tersimpan (`executive_signatures`); PDF laporan bertanda tangan belum |
| FR-EXE-03 | Approval reversal OTP acak | P0 | ✅ |
| FR-EXE-04 | Ringkasan dampak guru privat (tanpa peringkat; tampil "data belum cukup" hingga engine nyata) | P1 | ✅ |
| FR-EXE-05 | AI advisor (form + saran di portal kepsek) | P2 | ✅ |
| FR-DEV-01 | Bug report + status | P2 | ✅ |
| FR-DEV-02 | Audit viewer | P1 | ✅ |
| FR-DEV-03 | Satu halaman status sistem | P2 | ✅ |
| FR-DEV-04 | Audit reset ujian: aktor, alasan, waktu; terlihat developer & kepsek | P1 | ✅ |
| FR-OPS-01 | Backup harian + restore drill | P0 | 🔶 `scripts/backup.sh` + `restore-drill.sh` ada; cron/penjadwalan & drill belum dijalankan |
| FR-OPS-02 | Monitoring + alert (/api/health, metrics, uptime-check.sh) | P0 | 🔶 health + metrics + script ada; penjadwalan alert/uptime belum |
| FR-OPS-03 | Produksi tidak men-seed demo | P0 | ✅ |
| FR-OPS-04 | Inbox notifikasi in-app | P1 | ✅ |
| FR-OPS-05 | Audit viewer admin/kepsek | P1 | ✅ |
| FR-OPS-06 | Mutasi lintas fitur lewat fungsi domain dengan ID (bukan string nama); kontrak §11.4 | P0 | ✅ |
| FR-OPS-07 | Consent WhatsApp (opt-in/opt-out) + handshake nomor; antrean menghormati status | P0 | ✅ |
| FR-OPS-08 | Manajemen kunci MFA/receipt/case: panjang minimum, rotasi, fail-closed, tanpa fallback produksi | P0 | ✅ |
| FR-UI-01 | Hygiene UI: tanpa tombol mati, copy konsisten | P1 | ✅ |
| FR-UI-02 | **Fitur mock disembunyikan/ditandai; tidak ada data seed tampil sebagai nyata** | P0 | ✅ |
| FR-UI-03 | **Status di UI berasal dari server; tidak ada default lokal yang menyerupai data nyata** | P0 | ✅ |

### 8.11 Penilaian dampak guru — FR-TCH

Tujuan: memberi kepsek bukti dampak pengajaran **tanpa** peringkat, tanpa angka yang tidak bisa
ditelusuri. Menggantikan `teacherImpacts` seed dan tabel ranking.

| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-TCH-01 | Komponen dihitung dari data nyata (`ComputeTeacherImpact` di portal kepsek) | P1 | ✅ |
| FR-TCH-02 | Tidak ada peringkat. Ringkasan privat per guru (urut nama) | P1 | ✅ |
| FR-TCH-03 | Setiap komponen bisa di-drill-down (komponen + jumlah sampel tersedia) | P1 | ✅ |
| FR-TCH-04 | Ambang data minimum; jika kurang → "data belum cukup", bukan skor | P1 | ✅ |
| FR-TCH-05 | Hak jawab: guru menulis catatan; kepsek wajib meninjau sebelum dipakai (form guru + tinjauan kepsek) | P1 | ✅ |
| FR-TCH-06 | Akses hanya guru sendiri + kepsek; admin TU & piket tidak menerima skor | P1 | ✅ |
| FR-TCH-07 | Tidak dipakai untuk keputusan kepegawaian otomatis; hanya pembinaan (disclaimer UI) | P1 | ✅ |

### 8.12 Laporan perundungan & keselamatan — FR-BLY

Tujuan: laporan aman, ditangani dengan tenggat, pelapor terlindungi, keputusan manusia.
Menggantikan alur "1 laporan = 12 klaster".

| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-BLY-01 | Intake dari siswa/ortu/guru; target dipilih dari data siswa atau "tidak diketahui" (datalist) | P0 | ✅ |
| FR-BLY-02 | Bukti opsional (foto/dokumen) lewat unggahan aman (field ID bukti di laporan) | P0 | ✅ |
| FR-BLY-03 | Identitas pelapor **dienkripsi** (case cipher), disimpan terpisah (migrasi 028); akses dicatat | P0 | ✅ |
| FR-BLY-04 | Kode pelacakan untuk pelapor + status: BARU / TRIASE / DIPROSES / SELESAI / TIDAK_BERDASAR | P0 | ✅ |
| FR-BLY-05 | Triage ≤ 1 hari sekolah; kekerasan fisik/seksual/ancaman ≤ 4 jam (badge SLA per laporan) | P0 | ✅ |
| FR-BLY-06 | Komunikasi anonim dua arah antara pelapor dan BK (utas + balas di portal disiplin) | P1 | ✅ |
| FR-BLY-07 | Anti-retaliasi: pelapor tidak boleh disanksi karena melapor; setiap akses identitas dicatat | P0 | ✅ |
| FR-BLY-08 | Keputusan BK + alasan + tindak lanjut (konseling / ortu / sanksi) | P0 | ✅ |
| FR-BLY-09 | Tidak ada poin/sanksi otomatis dari laporan; poin hanya setelah keputusan | P0 | ✅ |
| FR-BLY-10 | Laporan palsu ditangani sebagai kasus terpisah, bukan pembalasan otomatis | P1 | ✅ |
| FR-BLY-11 | Laporan tidak bisa dihapus; hanya status berubah + audit | P0 | ✅ |
| FR-BLY-12 | Eskalasi ke kepsek untuk kasus berat + rekap SLA (kartu portal kepsek) | P0 | ✅ |

---

## 9. Aturan bisnis final

| ID | Aturan |
|---|---|
| BR-01 | Ujian mulai hanya jika lunas/dispensasi/tiket darurat — dicek server |
| BR-02 | Dispensasi 7 hari wajib alasan + surat; piutang tidak berubah; tercatat |
| BR-03 | Ledger append-only; reversal hanya entri baru; OTP `crypto/rand`, TTL ≤5 menit, sekali pakai |
| BR-04 | Rapor 35/25/25/15 konfigurabel & berversi; esai AI draf; tanpa ranking |
| BR-05 | Lencana hanya label positif terkurasi |
| BR-06 | Laporan perundungan: setiap laporan masuk BK; tidak ada sanksi otomatis; pelapor dilindungi |
| BR-07 | PKL: koordinat perangkat, Haversine server, luar radius = gagal |
| BR-08 | Anti-curang WARN→LOCK; unlock guru + alasan; tanpa lock permanen klien |
| BR-09 | Deadline per sesi; timer mulai saat sesi dimulai lewat aksi eksplisit |
| BR-10 | Tidak ada data contoh/nilai default yang terlihat nyata |
| BR-11 | Privasi UU PDP: retensi ≤90 hari untuk log teknis; catatan BK privat; AI tanpa PII |
| BR-12 | WA hanya urgent, lewat antrean berstatus |
| BR-13 | Tagihan lahir dari tarif resmi + periode, bukan seed/snapshot |
| BR-14 | Tidak ada peringkat orang (siswa/guru). Dampak guru dibahas privat dengan bukti |
| BR-15 | Setiap halaman punya empty state, error state, jalan keluar |
| BR-16 | **Skor guru wajib punya sampel minimum, bukti, dan hak jawab; tidak untuk keputusan otomatis** |
| BR-17 | **Identitas pelapor bullying terenkripsi; akses dicatat; tidak ada sanksi karena melapor** |
| BR-18 | **Fitur yang belum nyata tidak boleh tampil seolah jalan** — sembunyikan atau tandai |
| BR-19 | Ambang poin 50 = **usulan** konseling, 100 = tinjauan kepsek; keduanya tidak menjatuhkan sanksi otomatis |

---

## 10. Kebutuhan non-fungsional

| Kategori | Target |
|---|---|
| Performa | portal p95 < 500 ms; submit ujian p95 < 300 ms |
| Beban | 1.000 sesi CBT; 5xx < 1% |
| Ketersediaan | 99,5% jam sekolah |
| Keamanan | 0 P0/P1; semua mutasi ber-policy; secret fail-closed |
| Privasi | retensi terdokumentasi; PII tidak ke AI; identitas pelapor terenkripsi |
| Aksesibilitas | WCAG 2.1 AA dasar |
| Data | RPO ≤ 15 menit, RTO ≤ 2 jam |
| Biaya | ≤ Rp 600.000/bulan untuk 1 sekolah |
| Kualitas UI | 0 tombol mati; 0 angka mock; copy konsisten |

---

## 11. Keterhubungan data, fitur & UI

Bagian ini menjawab: **kalau satu orang melakukan satu aksi, data apa yang berubah, layar siapa
ikut berubah, dan lewat fungsi apa.** Tanpa ini, fitur bisa "ada" tetapi tidak tersambung.

### 11.1 Enam aturan keterhubungan

1. **Satu arah yang jelas:** UI → handler → fungsi domain bernama → data → builder → UI lain.
2. **Efek lintas fitur wajib punya fungsi domain**, bukan tempelan di handler atau di templ.
3. **ID, bukan nama.** Nama kelas/siswa/guru hanya untuk tampilan; relasi memakai ID.
4. **Satu agregat satu penulis.** Pembaca tidak menulis; penulis tidak menghitung ulang di UI.
5. **UI tanpa default yang menyerupai data.** Tidak ada "HADIR 06:48" atau "TERJADWAL" karangan.
6. **Efek harus terlihat.** Setelah aksi, layar terkait berubah lewat HTMX atau pada render berikutnya.

### 11.2 Rantai nilai per domain

| # | Rantai: pemicu → data → konsumen | Nyambung? |
|---|---|---|
| A | Guru toggle presensi → `attendances` (+ `violations` bila alpa) → beranda siswa, beranda ortu, rekap guru, meja BK | 🔶 violation memakai nama kelas hardcode |
| B | Bendahara terbit dispensasi → `dispensations` → beranda siswa (buka ujian), loket, kepsek | ✅ `state.ExamEligible` dipakai handler & badge |
| C | Ortu/siswa bayar → `paymentIntents` → callback HMAC → `invoices` + `ledger` → kwitansi, loket, gerbang ujian | 🔶 tagihan + UI bayar + intent ada; provider VA nyata belum |
| D | Kasir tunai + PIN → `ledger` (append) → `invoices.status` → kwitansi, laporan kas | ✅ |
| E | Guru tulis soal → `examQuestions` + kunci → siswa mulai (deadline server) → submit → skor MC server, esai antre → rapor | 🔶 antrean esai + rapor reproducible ada; bobot rapor belum konfigurabel |
| F | Siswa jawab kuis → `dailyQuiz` → `dailyQuizAvg` → skor holistik, dampak guru | ✅ timer kuis di server; engine dampak guru dari data |
| G | Siswa kirim refleksi → `studentReflection` → ortu lihat level, guru lihat agregat → empati & dampak guru | ❌ tidak ada agregasi; terjemahan statis |
| H | Ketua kelas alert kosong → `piketClassrooms` → radar piket → assign inval → `teacherImpacts` +5 | 🔶 radar dihitung dari jadwal + jurnal; poin inval → dampak belum tuntas |
| I | Siswa lapor bullying → `peerReports` → triage BK → `counselingSessions` → indeks transformasi → kepsek | 🔶 target by ID bila nama cocok; triage SLA, enkripsi, utas, eskalasi ada |
| J | Siswa check-in PKL → `pklAttendanceLogs` → wali kelas & DUDI → nilai PKL → rapor | ✅ koordinat browser + Haversine server; luar radius ditolak |
| K | Admin verifikasi berkas → `studentDocuments` → beranda siswa, arsip surat | ✅ |
| L | Login → sesi Redis → `attachAuth` → scope per peran → semua builder | ✅ |

### 11.3 Matriks dampak: aksi → data → UI lain

| Aksi (layar) | Data berubah | UI lain yang wajib berubah | Status |
|---|---|---|---|
| Guru tandai alpa | `attendances.status`, `violations` | beranda siswa, beranda ortu, rekap guru, meja BK, poin | 🔶 nama kelas hardcode `(XII TKJ 1)` |
| Bendahara beri dispensasi | `dispensations` | beranda siswa (tombol ujian), loket, kepsek | ✅ `handleStartExam` memanggil `ExamEligible` |
| VA callback lunas | `paymentIntents`, `invoices`, `ledger` | beranda siswa, loket, kwitansi, gerbang ujian | 🔶 ledger + kwitansi jalan; provider VA nyata belum |
| Kasir tunai | `ledger`, `invoices` | kwitansi, buku kas, gerbang ujian | ✅ |
| Siswa submit ujian | `examAttempts`, skor | pengawas, antrean esai guru, rapor | 🔶 rapor reproducible ada; bobot belum konfigurabel |
| Guru nilai esai | skor esai | rapor, KPI, ringkasan guru | 🔶 |
| Ketua kelas laporkan jam kosong | `piketClassrooms` | radar piket, daftar inval | 🔶 radar dari jadwal + jurnal; status turunan server |
| Piket assign inval | `piketClassrooms`, `teacherImpacts` | radar, ringkasan guru | 🔶 tulisan tidak terlihat di radar |
| Siswa lapor bullying | `peerReports` | meja BK, konseling, kepsek | 🔶 target by ID bila cocok, triage/SLA, enkripsi, utas |
| BK update konseling | `counselingSessions` | indeks transformasi, kepsek | 🔶 baseline `8`/`1` hardcode |
| Admin verifikasi dokumen | `studentDocuments.status` | beranda siswa, arsip surat | ✅ |
| Siswa check-in PKL | `pklAttendanceLogs` | wali kelas, DUDI, nilai PKL | ✅ koordinat browser, Haversine + radius di server |

### 11.4 Kontrak antar-fitur

| Kontrak | Pengirim | Penerima | Bentuk data | Aturan |
|---|---|---|---|---|
| K1 Presensi → Pelanggaran | guru | kesiswaan | `student_id` (UUID), `class_id`, `schedule_id`, `occurred_at`, `source` | tanpa nama/kelas sebagai kunci; poin dari pasal |
| K2 Pelanggaran → Poin | kesiswaan | beranda & BK | `violation_id`, `student_id`, `points`, `status` | poin tidak mengubah konseling otomatis |
| K3 Laporan → BK | siswa/ortu/guru | BK | `report_id`, `target_student_id?`, `reporter_hash`, `category`, `evidence_id`, `sla_due_at` | identitas pelapor terenkripsi; status enum |
| K4 BK → Konseling | BK | kesiswaan | `case_id`, `report_id?`, `student_id`, `plan`, `review_at` | satu arah; laporan tidak dihapus |
| K5 Konseling → Indeks | kesiswaan | kepsek | `active`, `recovered`, `relapsed` dari tabel | tanpa baseline karangan |
| K6 Ujian → Nilai | CBT | akademik | `attempt_id`, `student_id`, `exam_id`, `score`, `graded_by` | skor server; esai manusia final |
| K7 Nilai → Rapor | akademik | siswa/ortu | `report_version_id`, komponen, bobot | reproducible & berversi |
| K8 Tagihan → Gerbang ujian | keuangan | CBT | `student_id`, `eligible`, `reason`, `valid_until` | satu fungsi server; UI hanya menampilkan |
| K9 Dampak guru | akademik | kepsek/guru | `teacher_id`, komponen, `n`, `period` | hanya agregat; tanpa peringkat |

Setiap kontrak punya **satu fungsi domain** sebagai pintu (mis. `ExamEligible`, `RecordViolation`,
`OpenCase`). Handler tidak boleh merakit efek samping sendiri.

### 11.5 Kepemilikan data per domain

| Domain | Baca tabel | Tulis tabel | Langkah berikut | MS |
|---|---|---|---|---|
| Profil siswa | ✅ | shadow | bekukan blob | M1 |
| Tagihan & ledger | ✅ | shadow | satu-satunya sumber | M2 |
| Presensi | ✅ | shadow | bekukan blob | M4 |
| Bank soal & sesi | ✅ | shadow | bekukan blob | M3 |
| PKL & BKK | ✅ | shadow | bekukan blob | M5 |
| Kelas/jadwal/tahun | ✅ | langsung | — | — |
| Gerbang/inval/jurnal/izin | ✅ | langsung | — | — |
| Akun/MFA/audit | ✅ | langsung | — | — |
| Tugas | ❌ | ❌ | shadow → dual read → cutover | M1 |
| Pelanggaran | ❌ | ❌ | shadow → dual read → cutover | M1 |
| Tarif & tagihan baru | ❌ | ❌ | migrasi baru | M0 |
| Laporan perundungan & identitas pelapor | ❌ | ❌ | migrasi baru + enkripsi | M5 |
| Metrik dampak guru | ❌ | ❌ | hitung dari tabel, bukan seed | M5 |
| Surat & OTP | ❌ | ❌ | cutover setelah M5 | v1.1 |

### 11.6 Aturan migrasi

Aturan: satu agregat per PR; migrasi bernomor & idempoten; jangan edit migrasi applied;
rollback lewat feature flag. Kolom baru yang dipakai lintas fitur wajib mencatat asal-usulnya
(pemicu → tabel → konsumen) di komentar migrasi.

---

## 12. Jalur sampai beres

### 12.1 Workstream

| WS | Fokus | Pemilik | Depends |
|---|---|---|---|
| WS1 | Data & platform | Dev A | M0 |
| WS2 | Keuangan | Dev A | M0 |
| WS3 | CBT | Dev B | WS1 |
| WS4 | Akademik & operasional kelas | Dev B | WS3 |
| WS5 | Ops & keamanan | Dev A | M0 |
| WS6 | Administrasi, keadilan, keselamatan, UI | Dev B | M1 |

### 12.2 Milestone & gate

```
2026                 2027
Des        Jan        Feb        Mar        Apr        Mei        Jun
|--M0---|
      |-----M1-----|
                   |--M2--|
                   |--M3--|
                          |---M4---|
                                   |-----M5-----|
                                                 |---M6---| GA
```

| MS | Nama | Target | Durasi | Gate |
|---|---|---|---|---|
| **M0** | Integritas + fondasi tagihan + UI honesty | 25 Des 2026 | 3 mg | 0 record karangan; 0 UI mock tampil; tagihan bisa dibuat; backup + alert hidup |
| **M1** | Platform + administrasi dasar | 5 Feb 2027 | 6 mg | worker/storage staging; 2 cutover 0 diff; admin kelola siswa/guru/mapel/akun |
| **M2** | Uang nyata | 5 Mar 2027 | 4 mg | tagihan → bayar → ledger, selisih 0; ortu bisa bayar dari UI |
| **M3** | CBT siap ujian nyata | 26 Feb 2027 | 3 mg | 1.000 sesi; 0 kebocoran kunci; 0 cara menambah waktu |
| **M4** | Akademik + operasional | 26 Mar 2027 | 4 mg | rapor reproducible; rekap; **deteksi jam kosong nyata**; timer kuis server |
| **M5** | Peran lain + keadilan + keselamatan | 7 Mei 2027 | 6 mg | **guru & bullying nyata**; E2E 9 peran; IDOR hijau; 0 mock tampil |
| **M6** | Pilot & GA | 19 Jul 2027 | 10 mg | §1.1 dua belas syarat terpenuhi |

Gagal gate = potong scope, bukan turunkan standar.

### 12.3 Backlog

Format `T<ms>.<n>`. Satu PR = satu task ID.

#### M0 — Integritas + fondasi tagihan + UI honesty (G0)
| ID | Task | Menutup |
|---|---|---|
| T0.1 | Seed demo hanya non-produksi | FR-OPS-03, P0-1 |
| T0.2 | Hapus artefak demo dari logika mutasi | P2-2 |
| T0.3 | Check-in PKL jujur (endpoint + `MergeOwned`) | FR-PKL-02, P0-2 |
| T0.4 | Gatekeeper SPP di server | FR-FIN-07, P1-1 |
| T0.5 | Peer report minimal: target by ID, hapus klaster palsu | FR-BLY-01/09, P1-2 |
| T0.6 | Token per-jurnal DUDI | FR-PUB-06, P1-3 |
| T0.7 | OTP `crypto/rand` + Redis + tampil sekali | FR-EXE-03, P1-4 |
| T0.8 | Backup harian + restore drill + uptime alert | FR-OPS-01/02 |
| T0.9 | Sinkronkan klaim PETA & production-readiness | P2-4 |
| T0.10 | Test IDOR endpoint yang diperbaiki | G0 |
| T0.11 | Tarif & jenis tagihan (model + UI minimal) | FR-FIN-11 |
| T0.12 | Buat tagihan periode (idempoten, bisa dibatalkan) | FR-FIN-12 |
| T0.13 | Timer ujian mulai saat sesi dimulai | FR-CBT-12 |
| T0.14 | Nav ujian sesuai jadwal; hapus tombol mati | FR-CBT-13, FR-UI-01 |
| T0.15 | Halaman 404 | FR-PUB-09 |
| T0.16 | Hapus duplikasi status sistem | FR-DEV-03 |
| T0.17 | **UI honesty pass**: sembunyikan badge/empati statis, ranking, Rewind, hash QR palsu, URL PDF palsu; tandai fitur belum aktif | FR-UI-02, BR-18, MK-05/06/09/10/14/15 |
| T0.18 | Perbaiki tautan pelanggaran gerbang ke siswa (ID nyata, bukan `std-`+NISN) + hapus default fiktif | FR-DSC-02, MK-11 |
| T0.19 | Hapus status default palsu (HADIR 06:48, radar TERJADWAL) dan tampilkan status turunan server | FR-UI-03, MK-16 |

#### M1 — Platform + administrasi (G1)
| ID | Task | Menutup |
|---|---|---|
| T1.1 | Worker queue Redis: retry, dead-letter, status | FR-OPS-02 |
| T1.2 | Object storage + migrasi blob | FR-TU-05 |
| T1.3 | Observability: request ID, log, metrics, alert | FR-OPS-02 |
| T1.4 | Cutover **tugas** | P5 |
| T1.5 | Cutover **pelanggaran** | P5 |
| T1.6 | Feature flag per domain + rollback drill | P5 |
| T1.7 | CI: templ diff, govulncheck, integration | NFR |
| T1.8 | Profil sekolah + kop surat | FR-IDN-05/13 |
| T1.9 | Edit & nonaktifkan siswa | FR-IDN-08 |
| T1.10 | CRUD profil pendidik | FR-IDN-09 |
| T1.11 | Master jurusan & mapel | FR-IDN-10 |
| T1.12 | Ganti sandi mandiri + lupa sandi | FR-IDN-11 |
| T1.13 | Onboarding Admin TU terpandu | FR-IDN-12 |
| T1.14 | Akun lifecycle: buat, reset sandi/MFA, nonaktifkan, cabut sesi + audit | FR-IDN-14 |
| T1.15 | Lupa sandi via OTP WhatsApp (5 menit, sekali pakai) | FR-IDN-15 |
| T1.16 | Halaman privasi, syarat layanan, consent wali | FR-PUB-10 |
| T1.17 | Consent WhatsApp + handshake nomor | FR-OPS-07, MK-18 |
| T1.18 | Manajemen kunci + rotasi + fail-closed | FR-OPS-08 |
| T1.19 | Drop 6 tabel mati, sambungkan 5 tabel ke fitur | §20.5 |

#### M2 — Uang nyata (G2)
| ID | Task | Menutup |
|---|---|---|
| T2.1 | Provider VA + adapter + fake provider | D-03 |
| T2.2 | Intent + callback + expired/refund/ganda | FR-FIN-02 |
| T2.3 | Auto-billing tanggal 1 + diskon | FR-FIN-01 |
| T2.4 | Rekonsiliasi harian + alert | FR-FIN-03 |
| T2.5 | UI bayar siswa/ortu + instruksi VA | FR-FIN-13 |
| T2.6 | Kwitansi PDF + arsip + QR | FR-FIN-14, FR-TU-06 |
| T2.7 | Ekspor kas & tunggakan | FR-FIN-15 |
| T2.8 | Lengkapi tarif/tagihan: edit, batal, massal | FR-FIN-11/12 |
| T2.9 | Test: bayar ganda, replay, kas bersamaan, nominal negatif | G2 |
| T2.10 | Beasiswa & potongan yang mengubah tagihan belum dibayar | FR-FIN-16 |
| T2.11 | Roadmap biaya 3 tahun + pengeluaran dari data | FR-FIN-17, MK-17 |

#### M3 — CBT (G3)
| ID | Task | Menutup |
|---|---|---|
| T3.1 | Autosave + hydrate | FR-CBT-03 |
| T3.2 | Deteksi tidak bergantung JS | FR-CBT-05 |
| T3.3 | SSE proctoring + polling | FR-CBT-08 |
| T3.4 | Antrean esai + draf AI + approval | FR-CBT-06 |
| T3.5 | Bank soal: tipe, rubrik, versi | FR-CBT-01 |
| T3.6 | Jadwal sesi + token | FR-CBT-10 |
| T3.7 | Load test 300 → 1.000 | FR-CBT-11 |
| T3.8 | Edge case deadline, submit ganda, reconnect | BR-09 |
| T3.9 | Ujian susulan/remedial: jadwal, alasan, kebijakan nilai | FR-CBT-14 |

#### M4 — Akademik + operasional (G4)
| ID | Task | Menutup |
|---|---|---|
| T4.1 | Rekap nilai reproducible | FR-AKD-05 |
| T4.2 | Rapor 360 konfigurabel + versi + approval | FR-AKD-07 |
| T4.3 | Ekspor e-Rapor | FR-TU-03 |
| T4.4 | Daily quiz: pool + **timer server** | FR-AKD-04/14 |
| T4.5 | Kuesioner sikap + MAD | FR-AKD-06 |
| T4.6 | Rekap presensi + ekspor | FR-AKD-11 |
| T4.7 | Jadwal mingguan siswa/ortu | FR-AKD-12 |
| T4.8 | Validasi kehadiran guru ≥2 pengurus | FR-AKD-13 |
| T4.9 | **Radar jam kosong nyata**: jadwal + jurnal + 15 menit, hapus `cls-1` | FR-PKT-01, MK-03 |
| T4.10 | Riwayat gerbang & keterlambatan piket | FR-PKT-05 |

#### M5 — Peran lain + keadilan + keselamatan (G5)
| ID | Task | Menutup |
|---|---|---|
| T5.1 | Surat panggilan PDF + QR + scoping konseling | FR-DSC-06/07 |
| T5.2 | Riwayat kasus & arsip surat | FR-DSC-08 |
| T5.3 | Inbox notifikasi in-app | FR-OPS-04 |
| T5.4 | Audit viewer admin & kepsek | FR-OPS-05, FR-DEV-02 |
| T5.5 | Ekspor presensi & pelanggaran | FR-AKD-11 |
| T5.6 | KPI kepsek dari tabel + e-sign PDF | FR-EXE-01/02 |
| T5.7 | Audit aksesibilitas + perbaikan | NFR |
| T5.8 | Sembunyikan AI advisor dari v1.0 | FR-EXE-05 |
| T5.9 | **Engine dampak guru**: hitung dari tabel, bukti, ambang sampel, hak jawab | FR-TCH-01..07, FR-EXE-04, MK-01 |
| T5.10 | **Alur bullying penuh**: enkripsi identitas, bukti, triage SLA, status pelapor, dua arah, anti-retaliasi, audit akses, eskalasi | FR-BLY-01..12, MK-02/13 |
| T5.11 | Indeks transformasi dari kasus & konseling nyata | FR-DSC-05, MK-04 |
| T5.12 | Ringkasan dampak privat menggantikan ranking | FR-TCH-02, MK-14 |
| T5.13 | Audit reset ujian (aktor, alasan, waktu) | FR-DEV-04 |

#### M6 — Pilot (G6)
| ID | Task | Menutup |
|---|---|---|
| T6.1 | Rehearsal staging + restore drill | §1.1 #6 |
| T6.2 | Migrasi data dry-run | §1.1 #5 |
| T6.3 | Pelatihan operator/guru + manual | §1.1 #7 |
| T6.4 | Pilot 1 jurusan, 4 minggu | §1.1 #1, #9 |
| T6.5 | Runbook insiden + on-call | §1.1 #7 |
| T6.6 | Audit gap & mock register | §1.1 #10, #11 |
| T6.7 | Keputusan GA + checklist | §1.1 semua |
| T6.8 | Staging environment + mapping migrasi data | §1.1 #5, #6 |
| T6.9 | Pentest eksternal + perbaikan temuan | §1.1 #8 |
| T6.10 | Hypercare 2 minggu + SLA dukungan | §1.1 #9 |

### 12.4 Critical path

```
M0 ──▶ M1 (platform + admin) ──▶ M2 (uang) ──▶ M6
        └──▶ M3 (CBT) ──▶ M4 (akademik + piket) ──▶ M5 (guru + bullying) ──▶ M6
```

- **Kritis:** M0 → M1 → M2 → M6. T0.1 tanpa T0.11/12 = keuangan mati.
- **Paralel:** M2 & M3 (developer/tabel berbeda).
- **Tidak boleh:** M4 sebelum M3; M5 sebelum M4 (butuh data nilai & presensi).
- **Kalau mepet:** potong M5 non-inti (riwayat, ekspor) — jangan potong bullying/guru.

### 12.5 Kapasitas

| MS | Dev-days | Isi |
|---|---|---|
| M0 | 30 | integritas + tagihan + UI honesty + fix gerbang & status default |
| M1 | 57 | platform + administrasi + akun/privasi/consent/kunci + schema cleanup |
| M2 | 44 | VA, billing, bayar, PDF, ekspor, beasiswa, roadmap |
| M3 | 30 | autosave/SSE/load + ujian susulan |
| M4 | 32 | rapor, rekap, piket, timer kuis |
| M5 | 56 | guru + bullying + transformasi + audit reset |
| M6 | 32 | pilot + staging/migrasi + pentest + hypercare |
| **Total** | **281** | +15% ≈ **323 dev-days** |

323 dev-days ≈ 2 developer × 32 minggu efektif. Satu developer ≈ 64 minggu.
Target 19 Juli 2027 memakai 2 developer, dengan M6 sebagai buffer.

---

## 13. Definition of Done

### 13.1 Per item
1. Data dari tabel/domain — bukan blob baru.
2. Otorisasi & aturan bisnis dicek server.
3. Audit: aktor, waktu, alasan.
4. Idempoten; aksi destruktif berkonfirmasi.
5. Error & empty state jelas; tidak ada sukses palsu.
6. Test: unit + integrasi; E2E untuk uang/ujian/bullying.
7. Tidak ada data demo/nilai default karangan.
8. Tidak menambah dependency tanpa alasan.
9. Tidak ada tombol mati, copy campur bahasa, atau angka mock.
10. `go vet` + `go test` hijau.
11. Tracker §15, gap register §18.3, mock register §18.4 diperbarui.
12. FR P0/P1 punya lembar spec §19 dan acceptance-nya diuji.

### 13.2 Checklist rilis
`go vet` ✅ · `go test` ✅ · templ tanpa diff · migrasi DB kosong & berisi ✅ · `govulncheck` bersih ·
backup teruji restore · `/api/health` 200 · smoke E2E 9 peran · 0 P0/P1 · 0 gap/mock terbuka ·
runbook · rollback diuji.

---

## 14. Risiko

| Risiko | Pemicu | Mitigasi |
|---|---|---|
| T0.1 mematikan tagihan | tidak ada tagihan setelah seed mati | T0.11/12 di M0 yang sama |
| Fitur mock dipakai sekolah | angka seed dipercaya | T0.17 + BR-18, gate #11 |
| Skor guru disalahgunakan | dipakai untuk promosi | BR-16, FR-TCH-07, hak jawab |
| Laporan bullying tidak ditangani | tidak ada SLA/pemilik | FR-BLY-05/08, rekap SLA |
| Identitas pelapor bocor | akses tanpa audit | FR-BLY-03/07, enkripsi + audit |
| Laporan palsu/retaliasi | tidak ada perlindungan | FR-BLY-07/10, keputusan BK |
| Scope creep | task tanpa FR | §17 |
| Gate dilewati | tanggal mepet | potong scope |
| Provider VA/WA telat | belum kontrak | fake provider, D-03/04 |
| Backfill kotor | diff > 0 | comparator + uji salinan |
| Load CBT gagal | p95 naik | load test M3 |
| Data hilang | backup tak teruji | T0.8 + drill M6 |
| Developer tunggal | kapasitas | timeline ×2 (64 minggu); potong M5 non-inti |

---

## 15. Progress tracker

| MS | Status | Mulai | Target | Gate | Bukti |
|---|---|---|---|---|---|
| M0 | ✅ selesai | 7 Des 2026 | 25 Des 2026 | G0 | Fase 0 + T0.14/15/18 tuntas: seed non-prod, PKL jujur, gatekeeper SPP, OTP `crypto/rand`, token DUDI, tarif+tagihan, backup script, nav ujian per jadwal, 404 web, pelanggaran by UUID nyata. `go vet`+`go test` hijau |
| M1 | 🔶 hampir tuntas | 28 Des 2026 | 5 Feb 2027 | G1 | Tuntas di kode: worker retry+dead-letter, object storage S3+migrasi blob, observability (X-Request-ID+metrics), profil sekolah/pendidik/mapel, edit/nonaktif siswa, ganti/lupa sandi, onboarding terpandu, lifecycle akun (audit+alasan), consent WA+handshake, rotasi kunci, drop tabel mati, CI govulncheck+templ diff. **T1.4 slice 1**: shadow tugas (migrasi 026 `assignments`+`assignment_submissions`, syncDomain, flag `WESMK_DOMAIN_TASKS` default OFF) — teruji idempoten. **slice 2**: dual-read `assignments` (non-PII) di `loadStateForRole`, `ListAssignments`/`ListTaskSubmissions` (student app_id via join). **slice 3**: hydrate `taskSubmissions` scope-aware per siswa (`user.StudentProfileID`) di `buildStudentDashboard` (ortu ikut). **T1.5**: cutover pelanggaran — migrasi 027 shadow `student_violations`, `ListViolations` (student app_id), hydrate di `handleDisciplinePage` (flag `WESMK_DOMAIN_VIOLATIONS` default OFF), teruji idempoten. **T1.6**: rollback drill (`TestCutoverFlagsOffKeepBlob`) + runbook `docs/runbook-cutover.md` — flag OFF = blob utuh. Sisa: **flag ON + E2E (T1.4/T1.5 tutup)** |
| M2 | 🔶 sebagian | 8 Feb 2027 | 5 Mar 2027 | G2 | Tagihan periode, kas tunai, kwitansi PDF+QR, ekspor kas/tunggakan, rekonsiliasi harian jalan. **Gate G2 belum**: provider VA nyata belum ada, jadi SPP online belum bisa dipakai. |
| M3 | 🔶 sebagian | 8 Feb 2027 | 26 Feb 2027 | G3 | Bank soal, deadline server, timer kuis, lock/unlock + audit, esai antre, polling proctoring jalan. **Gate G3 belum**: SSE belum ada, beban 1.000 sesi belum terbukti (load test tidak terautentikasi). |
| M4 | ✅ selesai | 1 Mar 2027 | 26 Mar 2027 | G4 | Rapor reproducible + bobot per tahun (validasi total 100), rekap presensi + ekspor CSV, radar piket dari jadwal+jurnal, timer kuis server. Unit test hijau. |
| M5 | 🔶 sebagian | 29 Mar 2027 | 7 Mei 2027 | G5 | Engine dampak guru, bullying (enkripsi identitas, triage SLA, utas anonim, eskalasi), inbox, audit viewer, audit reset ujian jalan. **Gate G5 belum**: E2E 9 peran + IDOR gate belum dijalankan. |
| M6 | ⬜ | 10 Mei 2027 | 19 Jul 2027 | G6 | — |

Status naik hanya jika bukti gate ada di kolom terakhir.

> **Catatan audit 7 Des 2026:** status §8 diturunkan ke yang bisa dibuktikan kode — FR-FIN-02/13
> (provider VA masih `fake`), FR-CBT-08 (SSE belum ada), FR-CBT-11 (load test tidak terautentikasi),
> FR-AKD-07 (bobot rapor hardcode), FR-OPS-01 (backup belum terjadwal). M2–M5 dipindah dari ⬜ ke 🔶
> karena mekanisme intinya sudah ada, tetapi **gate tetap belum lulus**; M6 (pilot) masih ⬜.
> Setelah audit: bobot rapor kini per tahun ajaran (FR-AKD-07 ✅, M4 ✅) dan load test CBT
> sudah terautentikasi, tetapi belum dijalankan pada 1.000 sesi. `go vet`, `go test ./...`,
> dan `templ generate -check` hijau pada 7 Des 2026.

---

## 16. Keputusan

| ID | Keputusan | Default | Dibutuhkan |
|---|---|---|---|
| D-01 | Palet: SFS vs navy | **SFS** | sekarang |
| D-02 | Peran yayasan | tidak ada v1.0 | M5 |
| D-03 | Provider VA | sandbox + rekonsiliasi | 11 Jan 2027 |
| D-04 | Provider WA | webhook + status kirim | 11 Jan 2027 |
| D-05 | Formula rapor | 35/25/25/15 konfigurabel | 22 Feb 2027 |
| D-06 | Peer report | BK memutuskan | M0 |
| D-07 | Retensi log | 90 hari | M6 |
| D-08 | Hosting | VPS | M6 |
| D-09 | Audio Rewind | buat sendiri | v1.1 |
| D-10 | Cakupan pilot | 1 jurusan | M6 |
| D-11 | Ranking guru | **dihapus** | M5 |
| D-12 | AI advisor | **v1.1** | M5 |
| D-13 | Jenis tagihan | SPP + PKL + UKK | M0 |
| **D-14** | **Report bullying** | **v1.0 (M5)**; kalau belum selesai saat G5 → form disembunyikan, bukan dirilis palsu | M5 |
| **D-15** | **Skor guru dipakai untuk** | **pembinaan privat**; bukan promosi/penilaian resmi otomatis | M5 |

---

## 17. Change control

1. Ide/celah baru tidak langsung dikerjakan; tambahkan ke §18.3 atau §18.4.
2. Masuk milestone hanya jika menutup FR, P0/P1, atau gate.
3. Ubah ruang lingkup = naikkan versi PRD + catat di §15.
4. Tidak ada scope baru di tengah milestone berjalan.
5. Gate gagal = potong scope.
6. Satu PR = satu task ID.
7. Setiap baris register harus **selesai, ditunda, atau dihapus** dengan keputusan.
8. Task P0/P1 tidak dimulai sebelum spec §19 dan acceptance-nya ada.

---

## 18. Lampiran

### 18.1 Keputusan atas blueprint V3

| Bagian | Keputusan |
|---|---|
| 10 akar masalah, 7 pilar | diadopsi |
| 8 peran | dikoreksi jadi 9 |
| Go 1.23 + Fiber/Chi | ditolak |
| Tailwind/DaisyUI | ditolak |
| Palet navy/gold | ditolak |
| `internal/modules/*`, sqlc | ditolak |
| "38 tabel" | dikoreksi — 75 |
| Lock permanen 1,5 dtk, obfuskasi font, honeypot | ditolak |
| Peer report ≥10 laporan/3 klaster | diganti FR-BLY |
| Rapor tetap 35/25/25/15 | konfigurabel |
| Gatekeeper/timer/ledger/worker/storage | diadopsi |
| Roadmap 12 minggu | diganti §12 |
| Multi-subdomain | ditolak |
| Ranking guru & siswa | ditolak — BR-14 |

### 18.2 Dokumen terkait

| Dokumen | Peran |
|---|---|
| `AGENTS.md` | aturan kerja & gaya visual |
| `docs/review-2026-12-05.md` | bukti temuan P0–P2 |
| `docs/PETA-PROYEK.md` | peta teknis & status |
| `docs/production-readiness.md` | blocker & checklist deploy |
| `docs/master-plan-2026-11-23.md` | fase A–I, matriks data |
| `docs/pelajaran/` | catatan bug nyata |

### 18.3 Gap register — 28 celah

Register ini mencatat **keputusan ruang lingkup** (v1.0/v1.1/hapus), bukan status implementasi.
Status implementasi ada di §8; status gate ada di §15.

| # | Celah | FR | MS | Keputusan |
|---|---|---|---|---|
| A1 | Tidak ada UI pembayaran SPP | FR-FIN-13 | M2 | v1.0 |
| A2 | Tidak ada tarif & pembuatan tagihan | FR-FIN-11/12 | M0, M2 | v1.0 |
| A3 | Tidak bisa edit/hapus siswa | FR-IDN-08 | M1 | v1.0 |
| A4 | Tidak ada profil pendidik | FR-IDN-09 | M1 | v1.0 |
| A5 | Tidak ada ganti/lupa sandi | FR-IDN-11 | M1 | v1.0 |
| A6 | Tidak ada master jurusan & mapel | FR-IDN-10 | M1 | v1.0 |
| A7 | Tidak ada rekap presensi & jadwal | FR-AKD-11/12 | M4 | v1.0 |
| A8 | Tidak ada inbox notifikasi | FR-OPS-04 | M5 | v1.0 |
| A9 | Tidak ada arsip/unduh kwitansi & surat | FR-FIN-14, FR-TU-06 | M2, M5 | v1.0 |
| A10 | Tidak ada profil sekolah | FR-IDN-13 | M1 | v1.0 |
| A11 | Ekspor hanya e-Rapor | FR-FIN-15, FR-AKD-11 | M2, M5 | v1.0 |
| A12 | Tidak ada audit viewer | FR-OPS-05, FR-DEV-02 | M5 | v1.0 |
| A13 | 404 polos | FR-PUB-09 | M0 | v1.0 |
| B1 | Ujian mulai otomatis saat halaman dibuka | FR-CBT-12 | M0 | v1.0 |
| B2 | Nav ujian selalu tampil | FR-CBT-13 | M0 | v1.0 |
| B3 | Rewind menempati nav utama | FR-AKD-10 | M5 | v1.1 |
| B4 | Peringkat kinerja guru | FR-EXE-04, FR-TCH-02 | M5 | hapus |
| B5 | Validasi guru oleh 1 pengurus | FR-AKD-13 | M4 | v1.0 |
| B6 | OTP ditampilkan ulang | FR-EXE-03 | M0 | v1.0 |
| B7 | Copy janggal | FR-UI-01 | M0 | v1.0 |
| B8 | Tombol mati | FR-UI-01 | M0 | v1.0 |
| B9 | Jebakan bootstrap Admin TU | FR-IDN-12 | M1 | v1.0 |
| B10 | Piket/kesiswaan hanya form input | FR-PKT-05, FR-DSC-08 | M4, M5 | v1.0 |
| C1 | AI advisor sebelum data bersih | FR-EXE-05 | M5 | v1.1 |
| C2 | Rewind di v1.0 | FR-AKD-10 | M5 | v1.1 |
| C3 | Ranking guru | FR-TCH-02 | M5 | hapus |
| C4 | Lencana sebelum rapor reproducible | FR-AKD-08 | v1.1 | v1.1 |
| C5 | Duplikasi status sistem | FR-DEV-03 | M0 | hapus |

**Rekap:** 21 v1.0 · 4 v1.1 · 3 dihapus.

### 18.4 Mock register — 20 fitur yang terlihat nyata tetapi belum

Aturan: setiap baris harus **dibangun**, **disembunyikan**, atau **dihapus**. Tidak boleh
dibiarkan tampil. T0.17 adalah pembersihan awal; T5.9/T5.10 membangun dua yang paling penting.

| # | Fitur | Bukti mock | FR | Keputusan | MS |
|---|---|---|---|---|---|
| MK-01 | Dampak guru (skor & peringkat) | Dibaca seed; komponen `88` hardcode (`mutations.go:983`) | FR-TCH-01..07 | bangun | M5 |
| MK-02 | Peer report "12 klaster" | Hardcode jumlah & hash acak (`mutations.go:80-81`) | FR-BLY-01..12 | perbaiki minimal M0, penuh M5 | M0, M5 |
| MK-03 | Radar jam kosong | `cls-1` hardcode (`mutations.go:35-41`, `:681-687`) | FR-PKT-01 | sembunyikan M0, bangun M4 | M4 |
| MK-04 | Indeks transformasi | Kasus & status dari seed | FR-DSC-05 | bangun dari konseling | M5 |
| MK-05 | Lencana "Si Paling" | String statis per siswa di seed | FR-AKD-08 | sembunyikan, v1.1 | M0 |
| MK-06 | Terjemahan empatik ortu | Teks statis di seed | FR-AKD-09, FR-UI-02 | sembunyikan, v1.1 | M0 |
| MK-07 | Timer kuis 45 detik | Hanya JS klien (`app.js:204-225`) | FR-AKD-14 | bangun di server | M4 |
| MK-08 | "Bekal Ilmu" pasca-ujian | Tidak ada route/halaman | FR-CBT-07 | v1.1 | v1.1 |
| MK-09 | QR gerbang | Hash acak, tanpa validasi kartu (`mutations.go:1003`) | FR-PKT-03 | hapus hash, QR asli v1.1 | M0 |
| MK-10 | Tiket darurat 2 jam | URL PDF karangan (`mutations.go:847`) | FR-FIN-06 | hapus URL, dokumen nyata | M0 |
| MK-11 | Pelanggaran dari gerbang | `studentId: "std-"+nisn` (`mutations.go:1010`) | FR-DSC-02 | perbaiki ID nyata | M0 |
| MK-12 | Geofence PKL | Koordinat & EXIF dikarang (`mutations.go:259-279`) | FR-PKL-02 | bangun | M0 |
| MK-13 | Klaim "laporan dienkripsi" | Disimpan plaintext di blob | FR-BLY-03 | enkripsi nyata | M5 |
| MK-14 | Peringkat guru | Tabel ranking dari seed | FR-TCH-02 | hapus, ganti ringkasan privat | M0, M5 |
| MK-15 | Rewind | Halaman statis, nav aktif | FR-AKD-10 | sembunyikan, v1.1 | M0 |
| MK-16 | Presensi default "HADIR 06:48" | Dashboard mengarang saat tidak ada record (`ui_builder.go:302-308`) | FR-UI-03 | hapus default | M0 |
| MK-17 | Roadmap biaya pendidikan | Teks 3 tahun hardcode di templ; tabel `education_cost_roadmaps` tak dipakai | FR-FIN-17 | bangun dari data | M2 |
| MK-18 | Consent WhatsApp | Tabel `whatsapp_handshake_contacts` tanpa handler; antrean tetap kirim | FR-OPS-07 | bangun di onboarding | M1 |
| MK-19 | Analisis AI kepala sekolah | Saat AI mati/gagal, handler merender diagnosis karangan bernama guru tertentu (`ui_handlers.go` `handleHeadmasterAIAdvisorForm`) | FR-EXE-05 | **diperbaiki 10 Des**: tampilkan "tidak tersedia" | M1 |
| MK-20 | Baseline Indeks Transformasi | `ui_builder.go` mulai dari `recovered=8, relapsed=1` sehingga sekolah kosong tampak punya 8 kasus pulih | FR-DSC-05 | **diperbaiki 10 Des**: hitung dari sesi konseling saja | M1 |

**Rekap:** 13 dibangun/diperbaiki sampai GA · 2 diperbaiki sebagian (sisa v1.1) ·
4 disembunyikan/ditunda ke v1.1 · 1 dihapus. Tidak ada baris tanpa tujuan.

---

## 19. Spesifikasi fitur

FR di §8 menjawab *apa*. Bagian ini menjawab *bagaimana*, cukup detail untuk dikerjakan tanpa
menebak. Aturan: **satu FR P0/P1 tanpa lembar spec tidak boleh masuk sprint.**

Format tiap lembar: tujuan · aktor · alur · state · validasi · kasus tepi · acceptance.
Angka yang tertulis di sini adalah keputusan, bukan contoh.

### 19.0 Temuan audit & koreksi

| # | Temuan | Bukti / konflik | Koreksi |
|---|---|---|---|
| A-01 | 286 dev-days tidak muat 26,5 minggu | 286 ÷ 2 = 143 hari = 28,6 minggu | GA 28 Jun 2027; M6 8 mg sebagai buffer |
| A-02 | RPO 15 menit vs "backup harian" | dump harian = RPO 24 jam | base harian + **arsip WAL**; restore drill bulanan |
| A-03 | Rapor disebut konfigurabel, bobot hardcode | `math.go:10-13` | simpan bobot per tahun; default 35/25/25/15 |
| A-04 | Durasi ujian dari jadwal vs 90 menit tetap | `learning_handlers.go:121` | durasi per jadwal; 90 menit hanya default |
| A-05 | "MFA 4 peran" tanpa daftar | §8.1 | Admin TU, Bendahara, Kepsek, Developer |
| A-06 | Dispensasi: periode & URL dokumen dikarang | `mutations.go:544,547` | periode dari konteks; dokumen wajib diunggah |
| A-07 | Gerbang ujian ambigu: tagihan mana? | FR-FIN-07 | semua tagihan periode aktif; satu fungsi `ExamEligible` |
| A-08 | SLA bullying "1×24 jam" tanpa jam kerja | FR-BLY-05 | jam sekolah; kasus berat 4 jam wall-clock |
| A-09 | Ambang sampel dampak guru tidak ada | FR-TCH-04 | ≥20 siswa, ≥3 asesmen, ≥10 sesi |
| A-10 | Retensi 90 hari vs kebutuhan audit | BR-11 | log teknis 90 hari; audit keuangan 5 tahun |
| A-11 | Satu sesi aktif vs multi-perangkat | FR-PUB-07 | tetap satu; login baru mencabut sesi lama |
| A-12 | Multi-anak v1.1 vs akun ortu duplikat | FR-IDN-02 | batas v1.0 dicatat; dedupe nomor HP v1.1 |
| A-13 | Alert piket P2 padahal radar inti | FR-PKT-04 | status turunan radar jadi P1; notifikasi 15 menit tetap P2 |

### 19.1 Auth & sesi (FR-PUB-02..09)

**Tujuan:** satu pintu masuk yang tidak bisa dilewati. **Aktor:** semua peran.

**Alur:** 1) identifier + sandi → verifikasi Argon2id. 2) peran privileged tanpa TOTP → sesi
`mfa_pending`, hanya `/security` & `/login/mfa` terbuka. 3) TOTP ±1 langkah → sesi aktif.
4) Orang tua memakai magic link 15 menit, sekali pakai, terikat hash nomor HP.

**State:** `anon → mfa_pending → active → expired | revoked`.
**Validasi:** 5 gagal / 15 menit per akun+IP → blok 15 menit; sandi ≥10 karakter; sesi Redis 8 jam
absolut; satu sesi aktif per akun.
**Tepi:** akun nonaktif, token kedaluwarsa, magic link dipakai ulang, TOTP salah 5×, reset MFA oleh
Admin TU (audit + wajib enroll ulang), jam server bergeser.
**Acceptance:** magic link kedua → 410; login ke-6 → 429; sesi lama mati saat login baru; reset MFA
tercatat aktor + alasan.

### 19.2 Identitas & master data (FR-IDN-01..13)

**Tujuan:** data induk yang konsisten jadi dasar semua fitur. **Aktor:** Admin TU.

**Alur:** 1) onboarding siswa: validasi NISN unik, kelas di tahun aktif, HP wali. 2) satu transaksi:
user siswa + user wali + profil siswa + relasi wali. 3) master jurusan/mapel/kelas/jadwal.
4) rollover: pratinjau → pilih naik/tinggal/lulus → transaksi → audit.

**Validasi:** NISN & NIP unik; jadwal unik per (kelas, hari, jam); kelas tidak bisa dihapus bila berisi
siswa; tahun aktif tunggal; nomor HP wali dinormalisasi `+62`.
**Tepi:** NISN ganda, siswa pindahan, tahun aktif berganti saat ada tagihan, rollover diulang.
**Acceptance:** gagal satu langkah → tidak ada user/profil yatim; rollover dua kali menghasilkan jumlah
sama; siswa nonaktif tidak muncul di daftar kelas.

### 19.3 Tarif & pembuatan tagihan (FR-FIN-01/11/12)

**Tujuan:** tagihan lahir dari tarif resmi, bukan seed. **Aktor:** Bendahara, Admin TU.

**Alur:** 1) tarif per (jenis, jurusan?, tingkat?, tahun). 2) jalankan tagihan periode `YYYY-MM`:
untuk setiap siswa aktif non-alumni, buat satu tagihan per jenis bila belum ada. 3) diskon % dan
beasiswa 100% diterapkan; beasiswa penuh melewati pembuatan + catat pengecualian. 4) jatuh tempo
tanggal 10.

**State tagihan:** `UNPAID → PARTIAL → PAID`, `OVERDUE` diturunkan dari tanggal (bukan disimpan).
**Validasi:** unik (siswa, jenis, periode); nominal > 0; tarif hilang → lewati + laporan; siswa masuk
tengah bulan → **bulan penuh** (koreksi lewat diskon); perubahan tarif tidak retroaktif.
**Tepi:** jalankan dua kali, siswa lulus, beasiswa 100%, tagihan batal.
**Acceptance:** dua kali jalan → jumlah & nominal sama; total tagihan = Σ komponen; pembatalan hanya
untuk tagihan belum dibayar + audit.

### 19.4 Pembayaran & ledger (FR-FIN-02..05, FR-FIN-10, FR-FIN-13/14)

**Tujuan:** uang masuk sekali, tercatat sekali. **Aktor:** ortu/siswa, Bendahara, Kepsek.

**Alur:** 1) buat intent unik per (tagihan, nominal), kedaluwarsa 24 jam. 2) callback: verifikasi HMAC
+ timestamp ≤5 menit + idempoten per `provider_ref`. 3) nominal harus sama; update tagihan; append
ledger. 4) kas tunai: PIN 6 digit dibandingkan `hmac.Equal`; nominal ≤ sisa; kwitansi bernomor.
5) reversal: OTP Kepsek 6 digit (hash di Redis, TTL 5 menit, sekali pakai) → entri negatif baru.

**Validasi:** ledger tidak pernah di-UPDATE/DELETE; `SUM(ledger) = paid_amount`; satu `provider_ref`
satu entri; kelebihan bayar ditolak.
**Tepi:** callback ganda, nominal beda, intent kedaluwarsa, refund, kas bersamaan.
**Acceptance:** replay callback tidak menambah saldo; reversal mengubah status tagihan; kwitansi bisa
diunduh ulang oleh pemilik.

### 19.5 Gerbang ujian (FR-FIN-07)

**Tujuan:** satu definisi "boleh ujian" yang dipakai UI dan server. **Aktor:** siswa, Bendahara, Piket.

**Alur:** `ExamEligible(siswa, periode)` → 1) tidak ada tagihan periode → **boleh**. 2) semua tagihan
`PAID` → boleh. 3) ada tunggakan → cek dispensasi aktif (`valid_until > now`) atau tiket darurat aktif.
4) selain itu tolak + alasan. Fungsi yang sama mengisi badge di UI.

**Validasi:** endpoint mulai ujian memanggil fungsi ini; UI tidak bisa menimpa; tiket darurat 2 jam,
satu per ujian, penerbit + alasan + audit.
**Tepi:** alumni, profil kosong, VA `PENDING` (tidak dihitung lunas), kelebihan bayar.
**Acceptance:** POST langsung saat menunggak → 403; setelah dispensasi → 200; badge UI berubah tanpa
logika duplikat.

### 19.6 CBT (FR-CBT-01..13)

**Tujuan:** ujian yang tidak bisa diperpanjang atau dibuka dari klien. **Aktor:** guru, pengawas, siswa.

**Alur:** 1) bank soal MC (4 opsi, 1 kunci) & esai (rubrik); kunci tidak pernah dikirim ke klien.
2) jadwal: kelas, mapel, mulai/selesai, **durasi per jadwal**; token 6 karakter hanya v1.1 (FR-CBT-10). 3) mulai: di dalam
jendela + eligible + belum submit → `deadline = min(mulai+durasi, selesai)`. 4) autosave 10 detik.
5) submit idempoten; toleransi 60 detik; lewat itu ditolak. 6) esai masuk antrean guru, AI hanya draf,
nilai final manusia.

**State sesi:** `SCHEDULED → ACTIVE → SUBMITTED`, `ACTIVE → LOCKED` (3× pelanggaran fokus).
**Validasi:** waktu dari server; satu submisi per exam; sesi `LOCKED` tidak bisa submit; unlock guru +
alasan + audit; skor MC dihitung server.
**Tepi:** reconnect, submit ganda, browser mati, jam klien dimajukan, soal tanpa kunci.
**Acceptance:** mengubah jam perangkat tidak menambah waktu; submit kedua mengembalikan hasil pertama;
sesi terkunci ditolak sampai di-unlock.

### 19.7 Akademik, kuis & rapor (FR-AKD-01..14)

**Tujuan:** nilai yang bisa dihitung ulang & dipertanggungjawabkan. **Aktor:** guru, wali kelas, siswa.

**Alur:** 1) presensi = HADIR/SAKIT/IZIN/ALPA; baris **harian** (`schedule_id` kosong) dipakai gerbang,
guru kelas, dan izin; baris **per-slot** dipakai guru mapel. Baris harian tidak pernah menimpa baris slot.
2) izin ortu → antrean **piket** → setujui → baris harian diperbarui (baris slot yang sudah ada dibiarkan);
tolak → tidak ada perubahan. 3) kuis: satu percobaan per siswa per kuis; **45 detik per
soal dihitung server** dari `started_at`; lewat batas ditolak. 4) rapor: bobot per tahun (default
35 CBT / 25 kuis / 25 sikap / 15 presensi), komponen hilang = 0 + tanda, snapshot, approval, publish.

**Validasi:** guru hanya mengubah presensi kelas yang diampu (kini per kelas+tanggal, bukan per slot — D-07);
bobot total 100; rapor terbit tidak bisa diubah
(hanya versi baru); skor kuis = benar/total × 100.
**Tepi:** kuis belum ada (0 + tanda), siswa pindahan, hitung ulang setelah publish, guru terlambat
mengisi nilai.
**Acceptance:** hitung ulang input sama → angka sama; publish dua kali → versi baru; kuis setelah 45
detik ditolak server.

### 19.8 Kesiswaan & konseling (FR-DSC-01..08)

**Tujuan:** disiplin berbasis bukti, bukan poin otomatis. **Aktor:** guru, piket, BK, kepsek.

**Alur:** 1) pelanggaran dari gerbang / kelas / manual: pasal, poin, sumber, bukti. 2) duplikat dicegah
per (siswa, peristiwa). 3) poin per semester; 50 → **usulan** konseling; 100 → tinjauan kepsek.
4) kasus konseling: rencana, review 30/60 hari, status, catatan privat. 5) indeks transformasi dari
jumlah kasus nyata.

**Validasi:** pelanggaran punya `student_id` UUID + `class_id`; poin dari pasal; sanksi tidak otomatis;
catatan konseling hanya BK; pembatalan pelanggaran butuh alasan + audit.
**Tepi:** tap gerbang ganda, pelanggaran dicabut, banding, siswa pindah kelas.
**Acceptance:** satu peristiwa → satu pelanggaran; indeks berubah saat status kasus berubah; guru tidak
bisa membaca catatan konseling.

### 19.9 Laporan perundungan (FR-BLY-01..12)

**Tujuan:** laporan aman, ditangani dengan tenggat, pelapor terlindungi. **Aktor:** pelapor, BK, kepsek.

**Alur:** 1) form: kategori, lokasi, waktu, target (pilih siswa / tidak diketahui), cerita, bukti opsional.
2) identitas pelapor dienkripsi `AES-GCM` dengan `WESMK_CASE_KEY`; disimpan terpisah dari berkas.
3) kode pelacakan 10 karakter diberikan sekali. 4) triase: risiko fisik/seksual/ancaman → **4 jam**;
lainnya ≤ 1 hari sekolah. 5) status + alasan setiap transisi; komunikasi dua arah lewat kode.
6) keputusan: temuan, tindakan, jadwal tindak lanjut.

**State:** `BARU → TRIASE → DIPROSES → SELESAI | TIDAK_BERDASAR` (tidak ada hapus).
**Validasi:** kode 10 karakter rate-limit 5/jam; identitas hanya BK pemegang kasus; setiap akses
identitas dicatat; pelapor tidak boleh disanksi karena melapor; poin hanya setelah keputusan.
**Tepi:** laporan palsu, target tidak diketahui, bukti bukan gambar/PDF, pelapor anonim, kasus lintas
kelas, kunci enkripsi tidak diset (fitur mati, bukan plaintext).
**Acceptance:** akses identitas selalu berjejak; laporan tidak bisa dihapus; pelanggaran SLA terlihat;
kode salah tidak membocorkan keberadaan laporan.

### 19.10 Piket & gerbang (FR-PKT-01..05)

**Tujuan:** jam kosong terdeteksi dari jadwal & jurnal, bukan status hardcode. **Aktor:** piket, ketua kelas, guru.

**Alur:** 1) radar per slot: `LIBUR`, `BELUM`, `TERJADWAL`, `KOSONG` (lewat mulai+15 menit tanpa jurnal
& tanpa konfirmasi guru), `TERISI` (jurnal ada). 2) ketua kelas bisa menandai; alert masuk piket.
3) inval: pilih guru yang tidak mengajar di slot itu; satu penugasan per slot; +5 dampak sekali.
4) gerbang: NISN divalidasi; terlambat >15 menit → PASAL-02 unik per hari.

**Validasi:** status dihitung saat render, bukan disimpan; alert dedupe 15 menit; guru bisa konfirmasi
mengajar dalam 10 menit; tidak ada hash QR palsu.
**Tepi:** guru lupa jurnal, kelas gabungan, jadwal kosong, tap ganda, hari libur.
**Acceptance:** radar berubah setelah jurnal diisi; inval kedua ditolak; pelanggaran gerbang menunjuk
siswa yang benar.

### 19.11 PKL (FR-PKL-01..03)

**Tujuan:** kehadiran magang yang jujur sesuai batas teknologi. **Aktor:** siswa, wali kelas, pembimbing DUDI.

**Alur:** 1) penempatan: perusahaan, alamat, lat/lng, radius, pembimbing, PIN. 2) check-in: server
menghitung Haversine dari koordinat yang dikirim; satu per hari; foto opsional. 3) jurnal harian +
foto; approval lewat token sekali pakai 7 hari.

**Validasi:** jarak ≤ radius; check-in kedua ditolak; jurnal tanpa foto ditolak; token approval terikat
jurnal + kedaluwarsa.
**Tepi:** GPS ditolak, di dalam gedung tapi akurasi buruk, di luar radius, check-in ganda, pembimbing
tidak punya akun.
**Acceptance:** di luar radius → ditolak + jarak ditampilkan; approval kedua → 410; koordinat klien
tidak bisa diubah setelah tersimpan.

### 19.12 Dokumen & surat (FR-TU-01/02/06)

**Tujuan:** berkas dan surat resmi yang bisa diverifikasi. **Aktor:** siswa, Admin TU, kepsek.

**Alur:** 1) unggah: maks 5 MB, PDF/JPG/PNG, cek magic bytes, simpan lokal/S3. 2) verifikasi:
setuju/tolak + alasan; siswa melihat status. 3) surat: template, nomor urut per jenis/bulan, PDF, QR
berisi hash verifikasi, penanda tangan, arsip.

**Validasi:** satu nomor surat satu dokumen; QR hanya menjawab valid/tidak; tidak ada PII di halaman
verifikasi; file tanpa ekstensi dikenal ditolak.
**Tepi:** unggah ganda, nomor bentrok, template hilang, surat dibatalkan, file rusak.
**Acceptance:** file `.exe` ditolak; verifikasi QR tidak membocorkan nama; surat bisa diunduh pemilik.

### 19.13 Eksekutif, e-sign & operasi (FR-EXE-01..04, FR-OPS-01..06)

**Tujuan:** keputusan berbasis data & sistem yang bisa dipulihkan. **Aktor:** kepsek, developer.

**Alur:** 1) KPI dari tabel: kehadiran, kolektibilitas, kasus aktif, kelulusan. 2) e-sign: hash dokumen
+ HMAC kunci server + simpan tanda tangan + PDF. 3) backup: base harian + **arsip WAL** (RPO 15 menit),
retensi 30 hari, restore drill bulanan. 4) monitoring: health, 5xx >1%, DB down, queue lag, disk >80%.
5) worker: retry 3× backoff, dead-letter, halaman status. 6) seed hanya bila env ≠ production dan
flag seed eksplisit (mis. `WESMK_SEED_DEMO=1`).

**Validasi:** OTP reversal di-hash, TTL 5 menit, sekali pakai; tanda tangan bisa diverifikasi ulang;
produksi menolak seed; alert punya pemilik.
**Tepi:** WAL hilang, restore ke server baru, antrean macet, disk penuh, kunci HMAC diputar.
**Acceptance:** restore drill < 2 jam; produksi tidak pernah men-seed; OTP kedua ditolak; 5xx memicu alert.

### 19.14 Dampak guru (FR-TCH-01..07)

**Tujuan:** bukti dampak pengajaran, tanpa peringkat. **Aktor:** guru, kepsek.

**Alur:** 1) komponen: pertumbuhan nilai (delta asesmen sebanding), penurunan bingung (radar), validasi
sesi ≥2 pengurus, kelengkapan jurnal ≤24 jam, bonus inval. 2) skor = `0.45 growth + 0.25 confusion +
0.15 validation + 0.15 journal + bonus`, batas 100. 3) syarat tampil: ≥20 siswa, ≥3 asesmen, ≥10 sesi;
kurang → "data belum cukup". 4) guru melihat komponen + n + periode; bisa menulis catatan; kepsek
meninjau sebelum dipakai.

**Validasi:** hanya baca agregat; tanpa nama di agregat sekolah; tidak untuk promosi otomatis; bonus
inval maks 20.
**Tepi:** kelas kecil, guru baru, asesmen tidak sebanding, guru mengajar 2 mapel, data < 1 semester.
**Acceptance:** skor bisa dihitung ulang dari tabel; guru lain tidak bisa membuka; tidak ada tabel
peringkat di UI.

### 19.15 UI, aksesibilitas & keterhubungan (FR-UI-01..03, FR-OPS-06)

**Tujuan:** layar yang jujur dan saling terhubung. **Aktor:** semua.

**Alur:** 1) setiap status berasal dari server; tidak ada default lokal. 2) setelah mutasi, fragmen
terkait di-refresh lewat HTMX/OOB; tanpa reload manual. 3) navigasi per peran; tidak ada tautan mati.
4) empty/error state dengan jalan keluar.

**Validasi:** fokus terlihat (`#00AFA9`), target sentuh ≥48px, urutan heading benar, keyboard-only untuk
3 alur inti; kontrak §11.4 dipakai; tidak ada angka mock.
**Tepi:** JS mati, HTMX gagal, sesi habis di tengah form, layar 360px, pembaca layar.
**Acceptance:** uji keyboard 3 alur lolos; tidak ada tombol tanpa aksi; status berubah di layar lain
setelah aksi; axe tanpa pelanggaran kritis.

### 19.16 Akun, pemulihan & privasi (FR-IDN-14/15, FR-PUB-10, FR-OPS-08)

**Tujuan:** akun bisa dipulihkan tanpa membocorkan data, dan kunci tidak bisa ditebak.
**Aktor:** semua, Admin TU, kepsek.

**Alur:** 1) lupa sandi: masukkan identitas → respons sama ada/tidak → OTP 6 digit WA, TTL 5 menit,
3 percobaan → sandi baru → **semua sesi dicabut** → audit. 2) Admin TU: buat akun, reset sandi/MFA,
nonaktifkan, cabut sesi; alasan wajib; akun tidak dihapus. 3) consent wali saat onboarding:
checkbox + versi kebijakan + timestamp. 4) kunci: `WESMK_MFA_KEY` ≥32, `WESMK_RECEIPT_SECRET` ≥16,
`WESMK_CASE_KEY` 32; produksi menolak start bila kurang; rotasi dengan jendela dua kunci.

**Tepi:** nomor tidak terdaftar, OTP dipakai ulang, akun nonaktif, kunci hilang, permintaan hapus data.
**Acceptance:** OTP kedua → 410; reset mencabut semua sesi; consent menyimpan versi; produksi gagal
start tanpa kunci; tidak ada fallback MFA ke receipt secret di produksi.

### 19.17 Ujian susulan & remedial (FR-CBT-14)

**Tujuan:** siswa yang berhalangan tetap dinilai adil tanpa membuka celah.
**Aktor:** guru, piket, kepsek, siswa.

**Alur:** 1) guru/piket ajukan: siswa, ujian asal, alasan (sakit/izin/bencana), bukti, tanggal usul.
2) kepsek menyetujui → sesi baru dengan durasi & jadwal sendiri. 3) `attempt_kind` = `SUSULAN`
(nilai terakhir) atau `REMEDIAL` (nilai terbaik, hanya bila < KKM). 4) hasil tertaut ke ujian asal.

**Validasi:** satu susulan per ujian; remedial butuh nilai < KKM; tidak bisa dijadwalkan sendiri;
geerbang ujian tetap berlaku; audit persetujuan.
**Tepi:** jadwal bentrok, sesi terkunci, siswa pindah kelas, ujian asal dibatalkan.
**Acceptance:** siswa tidak bisa membuat sesi sendiri; rapor memakai kebijakan yang tersimpan;
setiap susulan punya approver + alasan.

### 19.18 Beasiswa, roadmap & pengeluaran (FR-FIN-16/17)

**Tujuan:** keringanan dan rencana biaya bisa dihitung, bukan teks statis.
**Aktor:** Bendahara, kepsek, ortu, siswa.

**Alur:** 1) beasiswa: jenis, persen, periode; hanya mengubah tagihan **belum dibayar**; >50% butuh
persetujuan kepsek; audit. 2) roadmap: sisa semester × tarif SPP + biaya sekali (PKL/UKK) + pengeluaran
alat praktik; tampilkan sudah dibayar vs sisa. 3) pengeluaran: kategori, nominal, tanggal, catatan;
siswa/ortu hanya melihat miliknya.

**Validasi:** tarif dari tabel; tidak retroaktif untuk tagihan lunas; total roadmap = Σ komponen;
pengeluaran > 0; akses per siswa.
**Tepi:** tarif berubah, beasiswa dicabut, siswa lulus, biaya PKL berbeda per jurusan.
**Acceptance:** mengubah beasiswa tidak mengubah kwitansi lama; roadmap cocok dengan tarif aktif;
ortu tidak bisa melihat pengeluaran siswa lain.

### 19.19 Consent & antrean WhatsApp (FR-OPS-07)

**Tujuan:** pesan hanya ke nomor yang setuju dan terverifikasi.
**Aktor:** wali, Admin TU, sistem.

**Alur:** 1) onboarding menyimpan nomor + consent + versi. 2) handshake: kirim PIN/pesan uji → wali
konfirmasi → `verified`. 3) antrean hanya mengirim bila `verified` dan tidak `opt-out`; status per
pesan (queued/sent/failed). 4) kata kunci berhenti menghentikan pesan non-darurat.

**Validasi:** nomor `+62`; satu nomor satu wali; retry 3× backoff; pesan darurat tetap dicatat walau
opt-out; tanpa PII berlebih.
**Tepi:** nomor berubah, opt-out lalu darurat, provider mati, nomor dipakai dua siswa.
**Acceptance:** opt-out menghentikan reminder; handshake tersimpan; kegagalan terlihat di antrean.

### 19.20 Audit reset ujian (FR-DEV-04)

**Tujuan:** setiap pembukaan sesi bisa dipertanggungjawabkan.
**Aktor:** guru, developer, kepsek.

**Alur:** reset/unlock/mass-reset menulis: aktor, siswa, ujian, alasan, waktu, deadline sebelum/sesudah.
Daftar bisa difilter per guru/siswa/tanggal; hanya developer & kepsek.

**Validasi:** log tidak bisa diubah/dihapus; reset tanpa alasan ditolak; mass-reset mencatat setiap siswa.
**Tepi:** reset gagal, siswa sudah submit, sesi tidak ada.
**Acceptance:** setiap reset punya baris audit; mass-reset menghasilkan N baris; tidak ada tombol reset
tanpa alasan.

---

### 19.21 Landing publik & pembayaran orang tua (FR-PUB-01, FR-FIN-13/14)

**Tujuan:** pintu publik yang tidak membocorkan data + orang tua bisa membayar tanpa datang.
**Aktor:** publik, ortu, siswa, Bendahara.

**Alur:** 1) landing: profil sekolah, CTA login/verifikasi, tanpa nama siswa. 2) ortu membuka tagihan
→ pilih → buat intent → instruksi VA + batas waktu. 3) status diperbarui lewat polling HTMX; setelah
lunas tampil kwitansi. 4) kwitansi PDF bernomor + QR hash; hanya pemilik bisa unduh.

**Validasi:** halaman publik tanpa PII; pembayaran hanya untuk tagihan milik anak; kwitansi immutable;
QR hanya menjawab valid/tidak.
**Tepi:** intent kedaluwarsa, bayar sebagian, kwitansi diminta ulang, akses lewat tautan lama.
**Acceptance:** ortu tidak bisa membuka tagihan anak lain; kwitansi bisa diunduh ulang; QR tidak
menampilkan nama.

### 19.22 Dispensasi, laporan & ekspor (FR-FIN-06/09/15)

**Tujuan:** keringanan terdokumentasi dan laporan yang cocok dengan ledger.
**Aktor:** Bendahara, kepsek, piket.

**Alur:** 1) dispensasi 7 hari: siswa, alasan, dokumen wajib, penerbit, berlaku sampai; gate ujian
membacanya. 2) tiket darurat 2 jam: piket/kepsek, satu per ujian, audit. 3) laporan: kas harian,
aging tunggakan, kolektibilitas; filter periode/kelas. 4) ekspor CSV dengan total yang sama.

**Validasi:** dispensasi tanpa dokumen ditolak; satu tiket aktif per siswa; total laporan =
Σ ledger; ekspor memakai filter yang sama dengan tampilan.
**Tepi:** dispensasi kedaluwarsa saat ujian, pembayaran di hari yang sama, ekspor besar.
**Acceptance:** gate membuka hanya dengan dispensasi aktif; total laporan = ledger; CSV bisa dibuka
Excel tanpa kehilangan nol di depan.

### 19.23 Audit viewer (FR-DEV-02)

**Tujuan:** perubahan data bisa ditelusuri tanpa membuka database.
**Aktor:** developer, kepsek.

**Alur:** filter aktor/aksi/entitas/tanggal → daftar read-only → detail sebelum/sesudah → ekspor CSV.

**Validasi:** hanya developer & kepsek; tidak bisa mengubah/menghapus; PII diminimalkan; retensi 5 tahun.
**Tepi:** volume besar, aktor sistem, aksi gagal.
**Acceptance:** setiap mutasi punya baris; filter cocok; tidak ada tombol edit/hapus.

---

## 20. Audit traceability

Dijalankan 5 Des 2026 terhadap `main`: **126 route**, **9 nav peran**, **75 tabel**, dan seluruh
FR. Tujuannya memastikan tidak ada kemampuan di kode yang tidak punya FR, dan tidak ada FR tanpa
pemilik data.

### 20.1 Temuan

| # | Temuan | Bukti | Keputusan |
|---|---|---|---|
| T-01 | Route akun (buat/reset/nonaktif/cabut) tanpa FR | `ui_handlers.go:143-152` | FR-IDN-14 |
| T-02 | Tidak ada alur lupa sandi mandiri | hanya reset oleh Admin | FR-IDN-15 |
| T-03 | Beasiswa punya route & fungsi, tanpa FR | `ui_handlers.go:1601`, `UpdateScholarship` | FR-FIN-16 |
| T-04 | Roadmap biaya statis; tabel `education_cost_roadmaps` tak dipakai | `parent_portal.templ:71-85` | FR-FIN-17, MK-17 |
| T-05 | Pengeluaran siswa ditulis tanpa FR | `/student/expense/add` | FR-FIN-17 |
| T-06 | Tidak ada ujian susulan/remedial | daftar route | FR-CBT-14 |
| T-07 | Tidak ada halaman privasi/consent | daftar route | FR-PUB-10 |
| T-08 | Tabel consent WA tanpa handler | `003_schema.sql:531` | FR-OPS-07, MK-18 |
| T-09 | Kunci MFA fallback ke receipt di dev | `config.go:113-116` | FR-OPS-08 |
| T-10 | Audit reset ujian ada route, tanpa FR | `/developer/resets` | FR-DEV-04 |
| T-11 | Staging & mapping migrasi data tidak eksplisit | §12 | T6.8 |
| T-12 | Pentest & hypercare tidak ada | §12 | T6.9, T6.10 |
| T-13 | Area sekolah (PPDB, perpus, inventaris, UKS, ekskul) tidak dinyatakan keluar | §6.3 | dinyatakan keluar v1.0 |
| T-14 | `parent_investment_records`, `student_expenses` tanpa pemilik | `003_schema.sql:458-475` | FR-FIN-17 |

### 20.2 Cakupan setelah v3.2

| Ukuran | Jumlah |
|---|---|
| FR | 134 (125 + 9 baru) |
| Lembar spec | 23 (15 + 5 + 3 baru) |
| Gap register | 28, semua punya FR + milestone |
| Mock register | 18, semua punya keputusan |
| Task | 91 |
| Route produk tanpa FR | 0 (route infrastruktur dikecualikan) |
| Tabel tanpa pemilik | 12 ditemukan; **0 setelah T1.19 + keputusan `tracer_studies`** |

### 20.3 Unknown yang harus dijawab (bukan tugas developer)

| # | Pertanyaan | Pemilik | Batas |
|---|---|---|---|
| U-01 | Provider VA & WhatsApp | Kepsek/Bendahara | 11 Jan 2027 |
| U-02 | Kalender sekolah & tanggal ujian | Kurikulum | sebelum M3 |
| U-03 | Daftar jurusan, kelas, guru nyata | Admin TU | M1 |
| U-04 | Kebijakan SPP: prorata, denda, beasiswa | Bendahara | M2 |
| U-05 | DPO & kebijakan retensi data | Kepsek | M6 |
| U-06 | Hosting, domain, TLS | Developer | M6 |
| U-07 | SK tim BK & kewenangan keputusan | Kepsek | M5 |
| U-08 | Format data lama (Excel/ebook) | Admin TU | M6 |

### 20.4 Cara mengulang audit

1. `grep -o 'HandleFunc("[A-Z]* /[^"]*' internal/httpapi/*.go` → bandingkan dengan §8.
2. `grep -rho 'CREATE TABLE IF NOT EXISTS [a-z_]*' internal/db/migrations` → setiap tabel harus muncul
di §11.5 atau dinyatakan arsip.
3. `NavFor` di `internal/ui/viewmodel.go` → setiap nav harus punya FR.
4. Setiap FR P0/P1 harus muncul di §19; setiap baris §18.3/§18.4 harus punya keputusan.

### 20.5 Tabel mati (ditemukan 5 Des 2026)

Dua belas tabel tidak punya satu pun referensi di kode Go di luar migrasi. Klaim "0 tabel tanpa
pemilik" di v3.1 salah; ini koreksinya (audit ulang 7 Des 2026 menemukan `tracer_studies`).

| Tabel | Ref | Keputusan |
|---|---|---|
| `ai_grading_drafts` | 0 | drop; dibuat lagi bila AI esai masuk v1.1 |
| `ai_lesson_summaries` | 0 | drop |
| `syllabi_documents` | 0 | drop |
| `question_difficulty_indices` | 0 | drop |
| `attitude_point_ledgers` | 0 | drop; poin sikap dari kuesioner (FR-AKD-06) |
| `peer_report_clusters` | 0 | drop; desain anti-klaster (§19.9) |
| `whatsapp_handshake_contacts` | 0 | dipakai T1.17 |
| `education_cost_roadmaps` | 0 | dipakai T2.11 |
| `parent_investment_records` | 0 | dipakai T2.11 |
| `student_expenses` | 0 | dipakai T2.11 |
| `notification_queues` | 0 | dipakai T5.3 |
| `tracer_studies` | 0 | belum dipakai; FR-PKL-05 ditunda ke v1.1 atau drop |

Drop dilakukan lewat migrasi baru (bukan edit migrasi lama), setelah memastikan tabel kosong di
staging. Total setelah T1.19: 69 tabel, semuanya punya konsumen.

## 21. Matriks izin per peran

Legenda: **W** tulis, **R** baca, **A** setujui, **own** hanya miliknya/kelasnya/anaknya, **–** tidak ada.
Angka ini yang diuji IDOR (G0/G5); UI hanya menyembunyikan, server tetap menolak.

| Resource | Siswa | Ortu | Guru | BK | Piket | Bendahara | Admin TU | Kepsek | Dev |
|---|---|---|---|---|---|---|---|---|---|
| Profil siswa | own R | child R | class R | R | R | R | W | R | R |
| Akun & sesi | own W | own W | own W | own W | own W | own W | W | R | R |
| Master data | R | R | R | R | R | R | W | R | R |
| Tarif | – | – | – | – | – | W | R | A | R |
| Tagihan | own R | child R | – | – | – | W | R | R | R |
| Pembayaran/ledger | own R | child R | – | – | – | W | R | R | R |
| Dispensasi | own R | child R | – | – | W tiket | W | – | A | R |
| Bank soal | – | – | own W | – | – | – | – | R | R |
| Sesi ujian | own W | – | own W | – | R | – | – | R | R |
| Presensi | own R | child R | own W | R | R, W izin | – | R | R | R |
| Jurnal | own R | – | own W | R | R | – | – | R | R |
| Nilai/rapor | own R | child R | own W | – | – | – | R | A | R |
| Pelanggaran | own R | child R | create | W | create | – | – | R | R |
| Laporan bullying | create | create | create | W | – | – | – | R agregat | – |
| Konseling | – | – | – | W | – | – | – | R agregat | – |
| Piket/gerbang | – | – | – | R | W | – | – | R | R |
| PKL | own W | – | W | – | – | – | W | R | R |
| Surat/dokumen | own R | child R | R | R | – | – | W | A | R |
| Audit | – | – | – | – | – | – | R | R | R |
| Pengaturan/kunci | – | – | – | – | – | – | – | R | W |

Aturan tambahan:
1. **Deny by default**; setiap handler memanggil `requireWebRole` + scope pemilik.
   *Belum seluruhnya*: bank soal & mass unlock belum scope pemilik (D-02/D-03).
2. BK tidak bisa membuka identitas pelapor tanpa audit; kepsek hanya melihat agregat.
   *Belum*: kepsek masih menerima detail kasus & konseling (D-01).
3. Developer tidak bisa membaca isi konseling, jawaban ujian, atau identitas pelapor.
4. Peran privileged (`admin_tu`, `treasurer`, `headmaster`, `developer`) hanya diberikan oleh
   Kepala Sekolah atau Developer; Admin TU hanya mengelola peran operasional, dan tidak dapat
   mereset sandi/MFA atau menonaktifkan akun privileged (sejak 10 Des 2026).

### 21.1 Drift matriks vs kode — audit 10 Des 2026

Matriks §21 adalah **target**, bukan status. Enam baris di bawah belum/usang terhadap kode;
perbaikan kode masuk M1, koreksi dokumen berlaku langsung.

| # | Klaim matriks | Kenyataan kode | Keputusan |
|---|---|---|---|
| D-01 | Kepsek "R agregat" | **Ditutup 10 Des**: snapshot tetap penuh tetapi melewati redaksi yang sama (kunci jawaban, rubrik, PIN DUDI, teks keluhan); portal kepsek hanya menampilkan status laporan tanpa identitas/narasi/utas. OTP milik kepsek sendiri tetap tampil | — |
| D-02 | Setiap handler pakai scope pemilik | **Ditutup 10 Des**: mass unlock hanya siswa di kelas yang diampu (+audit), hapus soal wajib pemilik, validasi jurnal hanya `isKetuaKelas`/`isSekretaris`, pelanggaran diikat ke `student_id` | — |
| D-03 | Guru "own W" bank soal | **Ditutup 10 Des**: `AddExamQuestion` menyimpan `teacherId`; `DeleteExamQuestion` menolak non-pemilik (soal legacy tanpa pemilik tetap bisa dibersihkan) | — |
| D-04 | Piket "Sesi ujian R" | `staffKeys["piket"]` tidak memuat `proctorStudents` | Hapus dari matriks |
| D-05 | Dev "Bank soal R" | `staffKeys["developer"]` hanya `bugReports` + `examResetLogs` | Hapus dari matriks |
| D-06 | Perubahan peran hanya Admin TU | Admin TU bisa memberi `headmaster`/`developer` | **Ditutup 10 Des**: `mayGrantRole` + `canManageAccount` |
| D-07 | Presensi unik per (siswa, jadwal, tanggal) | `attendances` hanya unik di `app_id`; UI guru menulis satu baris harian per kelas+tanggal | Perbaiki kode ke per-slot (M4) atau koreksi klaim |

---

## 22. Strategi uji, cutover & dukungan

### 22.1 Piramida uji

| Lapis | Cakupan | Target |
|---|---|---|
| Unit | `state/math`, aturan poin, eligibility, kripto | cabang kritis uang & ujian 100% |
| Integrasi | handler + Postgres + Redis (testcontainers/DB uji) | semua mutasi P0 |
| E2E | 9 peran, 6 alur wajib | 0 gagal sebelum gate |
| Beban | 1.000 sesi CBT, 200 pembayaran/menit | p95 < 500 ms, 5xx < 1% |
| Keamanan | IDOR 9 peran, CSRF, replay, rate limit | 0 temuan P0/P1 |
| Restore | backup + WAL ke server bersih | RTO < 2 jam, RPO ≤ 15 menit |

### 22.2 Enam alur E2E wajib

1. Login + MFA + lupa sandi + cabut sesi.
2. Admin onboarding siswa → tarif → tagihan → ortu bayar → gate ujian → ujian → nilai → rapor.
3. Guru presensi → pelanggaran → BK konseling → indeks transformasi.
4. Siswa lapor bullying → triase → keputusan → tindak lanjut → pelapor cek status.
5. PKL check-in → jurnal → approval DUDI → nilai.
6. Piket radar kosong → inval → dampak guru +5.

### 22.3 Data uji

Sintetis: 1 jurusan, 3 kelas, 90 siswa, 12 guru, 1 tahun ajaran, 3 bulan tagihan. Tidak memakai PII
nyata. Data lama sekolah dimigrasikan hanya setelah mapping disetujui (U-08).

### 22.4 Cutover & rollback

1) Bekukan input 1 hari; snapshot + WAL. 2) Migrasi + rekonsiliasi jumlah & total (siswa, tagihan,
ledger, presensi). 3) Parallel run 1 minggu: blob vs tabel, diff harus 0. 4) Aktifkan tabel sebagai
sumber baca per domain lewat feature flag. 5) Rollback = matikan flag, blob tetap utuh. 6) Hypercare
2 minggu: on-call jam sekolah, respons ≤ 4 jam, insiden P0 ≤ 1 jam.

**No-go:** diff > 0, restore gagal, 5xx > 1%, atau ada P0/P1 terbuka.

### 22.5 Batas audit dokumen

v3.2 adalah **baseline beku**. Setelah ini, perubahan hanya lewat §17: ide baru masuk register,
bukan langsung ke ruang lingkup. Dokumen tidak bisa membuktikan eksekusi; buktinya ada di gate §12.2
dan tracker §15. Audit berikutnya yang berguna adalah **audit kode per milestone**, bukan audit PRD
lagi.
