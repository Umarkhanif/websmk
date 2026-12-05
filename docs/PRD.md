# PRD WESMK v2.0 — Jalur Sampai Beres

**Versi:** 2.0 (menggantikan v1.0)
**Tanggal:** 5 Desember 2026
**Status:** aktif — satu-satunya acuan produk & urutan kerja
**Target GA:** April 2027 (1 sekolah, data nyata, 1 semester)
**Basis kode:** `main` @ 5 Des 2026 — 21.564 baris Go, 5.951 baris templ, 17 migrasi, 75 tabel, 49 file test
**Dokumen pendamping:** [`review-2026-12-05.md`](review-2026-12-05.md) (bukti temuan), [`PETA-PROYEK.md`](PETA-PROYEK.md) (peta teknis)

> **Aturan pakai:** dokumen ini menjawab tiga hal — *apa yang dibangun*, *kapan dianggap selesai*,
> dan *apa yang dikerjakan minggu ini*. Kalau ada ide baru, ia harus masuk ke salah satu milestone
> di §12 atau ditolak. Kalau ada konflik dengan `AGENTS.md` soal stack/gaya visual, `AGENTS.md` menang.

---

## 1. Definisi "BERES"

Ini bagian terpenting. Proyek ini tidak selesai ketika semua halaman ada — halaman sudah ada
sejak November. **Selesai berarti satu sekolah benar-benar bisa menjalankan satu semester penuh
dengan data nyata, tanpa developer ikut campur.**

### 1.1 Sembilan syarat GA

| # | Syarat | Bukti yang harus ada |
|---|---|---|
| 1 | 9 peran dipakai harian oleh pengguna nyata | log login & aksi per peran selama 30 hari pilot |
| 2 | Uang tertutup | satu bulan penuh: total ledger = total gateway + kas, selisih **0** |
| 3 | Ujian tidak bisa dicurangi lewat klien | 0 endpoint ujian yang menerima waktu/kunci/status dari browser; uji 1.000 sesi lulus |
| 4 | Nilai bisa dipertanggungjawabkan | rapor bisa dihitung ulang dari data sumber; versi rapor tersimpan |
| 5 | Tidak ada data karangan | 0 record dibuat tanpa input nyata (geofence, klaster, foto, nama perusahaan) |
| 6 | Bisa dipulihkan | backup harian + restore drill terbukti; RPO ≤ 15 menit, RTO ≤ 2 jam |
| 7 | Bisa dioperasikan tanpa developer | operator bisa deploy, rollback, dan menangani insiden dengan runbook |
| 8 | Aman | 0 temuan P0/P1 terbuka; matriks IDOR 9 peran hijau; `govulncheck` bersih |
| 9 | Stabil | 30 hari pilot tanpa insiden integritas data dan tanpa downtime > 30 menit |

Kalau salah satu belum terpenuhi, statusnya **belum beres** — apa pun jumlah fiturnya.

### 1.2 Yang **tidak** termasuk syarat beres

Ranking, Rewind, AI narasi rapor, AI empathy, PWA offline, Dapodik otomatis, multi-sekolah,
aplikasi native, BKK lanjutan. Semua ini bagus, tapi mengejar semuanya adalah cara paling
umum proyek seperti ini tidak pernah selesai.

---

## 2. Ringkasan produk & status

WESMK adalah ERP SMK: satu aplikasi untuk kehadiran, nilai & ujian, SPP, PKL, kesiswaan,
surat-menyurat, dan administrasi TU, dengan 9 peran dan scoping data per peran.

| Aspek | Status 5 Des 2026 |
|---|---|
| UI 9 peran | ✅ lengkap |
| Auth, sesi, MFA, scoping baca | ✅ teruji |
| Nilai & ujian di server | ✅ (kunci jawaban tidak ke siswa) |
| Keuangan | 🔶 jalur server siap, provider VA belum |
| Sumber data | 🔶 blob `app_state` + 5 domain dual-read |
| Integritas data | ❌ masih ada nilai karangan (lihat §12 M0) |
| Operasional | ❌ belum ada backup/monitoring/worker |
| **Layak data nyata** | ❌ **belum — gate G0** |

---

## 3. Masalah → hasil yang dijanjikan

| # | Masalah | Hasil yang dijanjikan | Diukur lewat |
|---|---|---|---|
| M1 | Ujian tidak bisa dipercaya | waktu & kunci di server; pengawas melihat status; siswa tidak bisa unlock | 0 kebocoran kunci, 0 manipulasi waktu |
| M2 | Uang bocor & menagih menyakitkan | setiap rupiah tercatat, bisa direkonsiliasi, dispensasi manusiawi | selisih rekonsiliasi 0 |
| M3 | Administrasi guru menyita waktu | absensi, jurnal, koreksi esai, rekap rapor < 10 menit/kelas | waktu isi jurnal per minggu |
| M4 | Disiplin & data siswa tidak jujur | pelanggaran tidak bisa disembunyikan, siswa juga tidak dihakimi | 100% kasus punya tindak lanjut |
| M5 | Orang tua buta progres 3 tahun | portal wali jelas, biaya tidak mengejutkan, arah lulusan terpetakan | ≥60% wali buka portal/bulan |

Fitur yang tidak memetakan ke salah satu dari lima ini masuk backlog, bukan roadmap.

---

## 4. Pengguna

**9 peran** (bukan 8 seperti blueprint V3 — `developer` sudah ada dan dibutuhkan untuk audit).

| Peran | Login | Portal | Catatan |
|---|---|---|---|
| Siswa | NISN + sandi | `/student/{tab}` | sub-flag: ketua kelas, sekretaris, alumni, PKL |
| Orang tua | magic link WA | `/parent/{tab}` | 1 akun = 1 anak (multi-anak di v1.1) |
| Guru | NIP + sandi | `/teacher/{tab}` | mapel, pengawas, wali kelas, pembimbing PKL |
| Kesiswaan/BK | sandi | `/discipline/{tab}` | satu-satunya yang boleh lihat catatan konseling |
| Piket | sandi | `/piket/{tab}` | radar kelas, inval, gerbang |
| Bendahara | sandi + MFA | `/treasurer/{tab}` | pemegang PIN kas |
| Admin TU | sandi + MFA | `/admin/{tab}` | master data, berkas, surat |
| Kepala sekolah | sandi + MFA | `/headmaster/{tab}` | KPI, approval, e-sign |
| Developer | sandi + MFA | `/developer/{tab}` | bug report, audit |

Yayasan **bukan** peran di v1.0 (keputusan D-02). Halaman publik: `/`, `/login`, `/verify/{hash}`,
`/pkl/approve/{token}`.

---

## 5. Prinsip yang tidak bisa ditawar

| ID | Prinsip | Konsekuensi |
|---|---|---|
| P1 | Server pemegang kebenaran | waktu, skor, saldo, status kunci, PIN, OTP, kunci jawaban tidak pernah dari klien |
| P2 | Jangan mengarang data | tidak ada koordinat/cluster/foto/nama perusahaan cadangan di jalur produksi |
| P3 | Tidak ada hukuman otomatis | AI dan ambang angka tidak menjatuhkan sanksi tanpa manusia |
| P4 | Minimisasi data publik | `/verify` hanya menjawab kode yang dikirim |
| P5 | Satu sumber kebenaran per agregat | blob **atau** tabel, bukan keduanya permanen |
| P6 | Aksesibilitas bukan tambahan | kontras AA, fokus terlihat, 48px, bisa tanpa mouse |
| P7 | Kalau tidak bisa di-backup & dipantau, belum selesai | backup, health, alert = bagian definisi selesai |

---

## 6. Ruang lingkup

### 6.1 v1.0 — GA (target April 2027)

Wajib ada agar syarat §1 terpenuhi: integritas (M0), platform (M1), keuangan (M2), CBT (M3),
akademik dasar + rapor (M4), peran lain (M5), pilot (M6).

### 6.2 v1.1 — setelah GA

Rapor badge & Rewind, multi-anak per wali, AI empathy translation, PWA, SSE penuh jika belum,
impor e-Rapor dua arah, Dapodik otomatis, BKK lanjutan.

### 6.3 Tidak dikerjakan

Ranking/leaderboard publik, fitur sosial, marketplace, LMS/video, aplikasi native,
multi-tenant, chatbot siswa.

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
| Desain | SFS skin: crimson `#C60C46`, amber `#FAA21B`, teal `#00AFA9`, Poppins/PT Serif | navy `#0B1730` + gold + Plus Jakarta | 5.951 baris templ memakai token ini |
| Sesi | Redis 8 jam, cookie Lax + CSRF | 12 jam, Strict | sudah berjalan & teruji |

**Diadopsi dari blueprint:** gatekeeper di server, ledger append-only, timer server, proctoring,
antrean pekerjaan, object storage, dan pengalaman "Bekal Ilmu"/Rewind sebagai tujuan produk.

---

## 8. Kebutuhan fungsional

Legenda: ✅ jalan & teruji · 🔶 sebagian · ⬜ belum. Prioritas: **P0** wajib sebelum data nyata,
**P1** wajib untuk GA, **P2** v1.1.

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

### 8.2 Identitas & master data
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-IDN-01 | Onboarding siswa + akun + wali dalam satu transaksi | P0 | ✅ |
| FR-IDN-02 | Satu wali untuk beberapa anak | P2 | ⬜ |
| FR-IDN-03 | Tahun ajaran aktif tunggal, kelas, jadwal | P0 | ✅ |
| FR-IDN-04 | Rollover tahun ajaran + audit | P1 | ✅ |
| FR-IDN-05 | Profil sekolah + tarif SPP per tahun | P1 | ⬜ |
| FR-IDN-06 | Impor CSV siswa/guru + laporan baris gagal | P2 | ⬜ |
| FR-IDN-07 | Ubah peran akun + audit | P2 | ⬜ |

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

### 8.7 Piket
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-PKT-01 | Radar kelas kosong dari jadwal nyata | P1 | ✅ |
| FR-PKT-02 | Penugasan inval + poin | P1 | ✅ |
| FR-PKT-03 | Log gerbang tervalidasi NISN | P1 | ✅ |
| FR-PKT-04 | Alert otomatis 15 menit | P2 | ⬜ |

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

### 8.10 Eksekutif, developer, ops
| ID | Kebutuhan | Pri | Status |
|---|---|---|---|
| FR-EXE-01 | KPI dari tabel | P1 | 🔶 |
| FR-EXE-02 | E-sign hash + HMAC + PDF | P1 | 🔶 |
| FR-EXE-03 | Approval reversal dengan OTP acak | P0 | 🔶 |
| FR-DEV-01 | Bug report + status | P2 | ✅ |
| FR-DEV-02 | Audit viewer | P2 | ⬜ |
| FR-OPS-01 | Backup harian + restore drill | P0 | ⬜ |
| FR-OPS-02 | Monitoring + alert | P0 | ⬜ |
| FR-OPS-03 | Produksi tidak men-seed data demo | P0 | ⬜ |

---

## 9. Aturan bisnis final

| ID | Aturan |
|---|---|
| BR-01 | Ujian hanya mulai jika lunas **atau** dispensasi aktif **atau** tiket darurat aktif — dicek di server |
| BR-02 | Dispensasi 7 hari wajib alasan + surat; tidak mengubah piutang; tercatat dan tidak bisa dihapus |
| BR-03 | Ledger append-only; koreksi hanya entri pembalik; OTP 6 digit dari `crypto/rand`, TTL ≤5 menit, sekali pakai, hanya untuk kepsek |
| BR-04 | Rapor 35/25/25/15 **konfigurabel & berversi**; nilai esai AI hanya draf; tidak ada ranking; bukan pengganti e-Rapor |
| BR-05 | Lencana hanya label positif yang dikurasi manusia |
| BR-06 | Peer report: setiap laporan masuk BK; tidak ada sanksi otomatis; ambang hanya untuk prioritas; pelapor dilindungi |
| BR-07 | PKL: koordinat dari perangkat, Haversine di server, di luar radius = gagal; `exifVerified` hanya setelah file nyata diperiksa |
| BR-08 | Anti-curang bertingkat: WARN → 3× → LOCK; unlock hanya guru + alasan; tidak ada lock permanen dari klien; tanpa obfuskasi font/honeypot |
| BR-09 | Deadline per sesi di server; perpanjangan hanya lewat dispensasi tercatat |
| BR-10 | Tidak ada data contoh/nilai default yang terlihat nyata di jalur produksi |
| BR-11 | Privasi UU PDP: IP/fingerprint ≤90 hari, catatan BK privat, WA ortu tidak tampil ke peran lain, AI tanpa PII |
| BR-12 | WA hanya untuk urgent (absensi, kwitansi, status ujian, surat panggilan); lewat antrean berstatus |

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
| Surat & OTP | ❌ | ❌ | cutover setelah M5 | v1.1 |

Aturan: satu agregat per PR; migrasi baru bernomor & idempoten; jangan edit migrasi applied;
rollback lewat feature flag domain.

---

## 12. Jalur sampai beres

### 12.1 Workstream & kepemilikan

| WS | Fokus | Pemilik utama | Bergantung pada |
|---|---|---|---|
| WS1 | Data & platform (worker, storage, cutover, CI) | Dev A | M0 |
| WS2 | Keuangan (VA, billing, rekonsiliasi) | Dev A | WS1 |
| WS3 | CBT & ujian | Dev B | WS1 (queue/storage) |
| WS4 | Akademik & rapor | Dev B | WS3 (data nilai) |
| WS5 | Ops & keamanan (backup, monitor, IDOR) | Dev A | M0 |
| WS6 | Produk/UX per peran & dokumentasi | Dev B | berjalan paralel |

Kalau tim hanya 1 orang: urutan tetap M0 → M1 → M2 → M3 → M4 → M5 → M6, durasi ×1,8.

### 12.2 Milestone & gate

Setiap gate adalah **gerbang keras**. Gagal gate = potong scope, jangan turunkan standar.

```
2026            2027
Des        Jan        Feb        Mar        Apr
|--M0--|
   |----M1----|
        |----M2----|
             |----M3----|
                  |--M4--|
                     |--M5--|
                        |----M6----|  GA
```

| MS | Nama | Target | Durasi | Gate (harus terbukti) |
|---|---|---|---|---|
| **M0** | Integritas & kebenaran data | 18 Des 2026 | 2 mg | 0 record karangan; endpoint langsung menolak; backup + alert hidup |
| **M1** | Platform selesai | 15 Jan 2027 | 3–4 mg | worker & storage di staging; 2 agregat cutover 0 diff; CI gate aktif |
| **M2** | Uang nyata | 5 Feb 2027 | 3 mg | 1 bulan staging: ledger = gateway + kas, selisih 0 |
| **M3** | CBT siap ujian nyata | 26 Feb 2027 | 3 mg | 1.000 sesi; 0 kebocoran kunci; 0 cara menambah waktu |
| **M4** | Akademik & rapor | 19 Mar 2027 | 3 mg* | nilai bisa dihitung ulang; rapor berversi; tanpa ranking |
| **M5** | Peran lain & hardening | 2 Apr 2027 | 2 mg | E2E 9 peran + matriks IDOR hijau |
| **M6** | Pilot & GA | 30 Apr 2027 | 4 mg | §1.1 sembilan syarat terpenuhi |

\* M4 diberi 3 minggu karena ada buffer libur Lebaran. Semua tanggal adalah target, dievaluasi
ulang di setiap gate; jangan jadi kontrak yang memaksa melewati gate.

### 12.3 Backlog per milestone

Task hanya boleh masuk kalau menutup FR, temuan review, atau gate. Format: `T<ms>.<n>`.

#### M0 — Integritas (gate G0)
| ID | Task | Menutup | Bukti |
|---|---|---|---|
| T0.1 | Seed demo hanya di non-produksi; produksi kosong → onboarding | FR-OPS-03, review P0-1 | test prod + DB kosong |
| T0.2 | Hapus artefak demo dari logika mutasi (nama PT, foto Unsplash, `jrn-tkj-01`, cluster 12) | P2-2 | grep bersih; test |
| T0.3 | Check-in PKL: kirim koordinat, Haversine server, tolak di luar radius, EXIF hanya setelah file | FR-PKL-02, P0-2 | test tanpa koordinat & luar radius |
| T0.4 | Gatekeeper SPP di `StartExam` + 3 jalur kelayakan | FR-FIN-07, P1-1 | test endpoint langsung |
| T0.5 | Peer report: target by ID, klaster nyata, BK memutuskan | FR-DSC-03/04, P1-2 | test 1 laporan → masuk antrean |
| T0.6 | Token per-jurnal DUDI; hapus tampilan jurnal by ID | FR-PUB-06, P1-3 | test token salah/kedaluwarsa |
| T0.7 | OTP reversal `crypto/rand` + Redis + hapus dari blob/default | BR-03, P1-4 | test OTP tidak ada di state |
| T0.8 | Backup harian + restore drill + uptime alert `/api/health` | FR-OPS-01/02 | dokumen drill + alert uji |
| T0.9 | Sinkronkan klaim PETA & production-readiness | P2-4 | diff dokumen |
| T0.10 | Test IDOR untuk semua endpoint yang diperbaiki | Gate G0 | test matrix |

#### M1 — Platform (gate G1)
| ID | Task | Menutup |
|---|---|---|
| T1.1 | Worker queue Redis: retry, dead-letter, status job | FR-OPS-02 |
| T1.2 | Object storage adapter + presigned upload + migrasi blob lama | FR-TU-05 |
| T1.3 | Observability: request ID, log terstruktur, `/metrics`, alert | FR-OPS-02 |
| T1.4 | Cutover agregat **tugas**: shadow → dual read → cutover | P5 |
| T1.5 | Cutover agregat **pelanggaran** | P5 |
| T1.6 | Feature flag per domain + latihan rollback | P5 |
| T1.7 | CI: diff `templ generate`, `govulncheck`, integration | NFR |
| T1.8 | Profil sekolah + tarif SPP per tahun | FR-IDN-05 |

#### M2 — Keuangan (gate G2)
| ID | Task | Menutup |
|---|---|---|
| T2.1 | Pilih provider VA + adapter + fake provider untuk staging | D-03 |
| T2.2 | Intent VA + callback + expired/refund/ganda | FR-FIN-02 |
| T2.3 | Auto-billing tanggal 1 + diskon KIP/beasiswa | FR-FIN-01 |
| T2.4 | Rekonsiliasi harian + alert selisih | FR-FIN-03 |
| T2.5 | Kwitansi PDF + QR `/verify` | FR-TU-02 |
| T2.6 | Laporan kas/tunggakan + ekspor | FR-FIN-09 |
| T2.7 | Reminder WA lewat worker (status + retry) | FR-FIN-08 |
| T2.8 | Test: bayar ganda, callback replay, kas bersamaan, nominal negatif, invoice orang lain | Gate G2 |

#### M3 — CBT (gate G3)
| ID | Task | Menutup |
|---|---|---|
| T3.1 | Autosave + hydrate dari Redis saat ganti perangkat | FR-CBT-03 |
| T3.2 | Deteksi pelanggaran tidak bergantung JS + audit | FR-CBT-05 |
| T3.3 | SSE proctoring + fallback polling | FR-CBT-08 |
| T3.4 | Antrean esai + draf AI + approval guru | FR-CBT-06 |
| T3.5 | Bank soal: tipe, rubrik, versi | FR-CBT-01 |
| T3.6 | Jadwal sesi + token ujian | FR-CBT-10 |
| T3.7 | Load test 300 → 1.000 + optimasi | FR-CBT-11 |
| T3.8 | Edge case deadline, submit ganda, reconnect | BR-09 |

#### M4 — Akademik (gate G4)
| ID | Task | Menutup |
|---|---|---|
| T4.1 | Rekap nilai reproducible per mapel | FR-AKD-05 |
| T4.2 | Rapor 360 konfigurabel + versi + approval wali kelas | FR-AKD-07, D-05 |
| T4.3 | Ekspor e-Rapor | FR-TU-03 |
| T4.4 | Daily quiz: pool, timer server, attempt unik | FR-AKD-04 |
| T4.5 | Kuesioner sikap + MAD | FR-AKD-06 |
| T4.6 | Lencana positif + kurasi label | FR-AKD-08 |

#### M5 — Peran lain (gate G5)
| ID | Task | Menutup |
|---|---|---|
| T5.1 | Surat panggilan PDF + QR + scoping konseling | FR-DSC-06/07 |
| T5.2 | Piket: alert 15 menit + notifikasi inval | FR-PKT-04 |
| T5.3 | TU: impor CSV + Dapodik ekspor dengan laporan | FR-IDN-06, FR-TU-04 |
| T5.4 | Kepsek: KPI dari tabel + e-sign PDF | FR-EXE-01/02 |
| T5.5 | Developer: audit viewer | FR-DEV-02 |
| T5.6 | Audit aksesibilitas + perbaikan | NFR |

#### M6 — Pilot (gate G6)
| ID | Task | Menutup |
|---|---|---|
| T6.1 | Rehearsal staging + restore drill | §1.1 #6 |
| T6.2 | Migrasi data dry-run di salinan produksi | §1.1 #5 |
| T6.3 | Pelatihan operator/guru + manual | §1.1 #7 |
| T6.4 | Pilot 1 jurusan, 4 minggu, data terbatas | §1.1 #1, #9 |
| T6.5 | Runbook insiden + on-call | §1.1 #7 |
| T6.6 | Keputusan GA + checklist rilis | §1.1 semua |

### 12.4 Critical path

```
M0 ──▶ M1 (worker+storage) ──▶ M2 (VA) ──▶ M6
        └──▶ M3 (CBT) ──▶ M4 (rapor) ──▶ M5 ──▶ M6
```

- **Jalur kritis:** M0 → M1 → M2 → M6. Keterlambatan worker/storage menunda uang dan pilot.
- **Paralel aman:** M3 bisa jalan bersamaan M2 (dua developer berbeda).
- **Tidak boleh paralel:** M4 sebelum M3 selesai (butuh data nilai ujian nyata).
- **Kalau waktu mepet:** potong M5 (kesiswaan lanjutan, Dapodik) — jangan potong M0/M1/M2.

### 12.5 Kapasitas & estimasi

| MS | Dev-days | Catatan |
|---|---|---|
| M0 | 16 | perbaikan terarah + test, bukan refactor |
| M1 | 26 | worker/storage/cutover/CI |
| M2 | 26 | provider + rekonsiliasi + test |
| M3 | 26 | autosave/SSE/load test |
| M4 | 18 | rapor + ekspor |
| M5 | 18 | peran lain + a11y |
| M6 | 22 | pilot & dokumentasi |
| **Total** | **152** | +20% buffer ≈ **182 dev-days** |

182 dev-days ≈ 2 developer × 18 minggu efektif. Kalau 1 developer: ~36 minggu (8–9 bulan).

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
8. Tidak menambah dependency tanpa alasan (aturan lazy `AGENTS.md`).
9. `go vet ./...` + `go test ./...` hijau.
10. Tracker §15 diperbarui.

### 13.2 Checklist rilis
`go vet` ✅ · `go test` ✅ · `templ generate` tanpa diff · migrasi di DB kosong & berisi ✅ ·
`govulncheck` bersih · backup terbaru teruji restore · `/api/health` 200 · smoke E2E 9 peran ·
0 P0/P1 · runbook diperbarui · rollback diuji.

---

## 14. Register risiko

| Risiko | Pemicu (trigger) | Mitigasi |
|---|---|---|
| Scope creep | task tanpa FR/gate | change control §17 |
| Gate dilewati karena deadline | tanggal mepet | potong scope, bukan gate |
| Provider VA/WA terlambat | belum ada kontrak saat M2 mulai | fake provider; adapter; keputusan D-03/D-04 |
| Data lama kotor saat backfill | diff > 0 saat dual read | comparator, laporan, uji di salinan |
| Load CBT gagal | p95 naik / 5xx > 1% | load test awal M3, pooling, polling fallback |
| Insiden integritas saat pilot | record tanpa input nyata | M0 + test langsung + audit mingguan |
| Kehilangan data | tidak ada backup teruji | T0.8 + drill M6 |
| Developer tunggal | kapasitas | timeline ×1,8; potong M5 |
| Kebocoran PII | AI menerima teks siswa | BR-11, anonimisasi, audit prompt |
| Regresi UI | ubah CSP/JS | smoke per peran, screenshot manual |

---

## 15. Progress tracker (hidupkan setiap minggu)

| MS | Status | Mulai | Target | Gate | Bukti |
|---|---|---|---|---|---|
| M0 | ⬜ | 7 Des 2026 | 18 Des 2026 | G0 | — |
| M1 | ⬜ | 21 Des 2026 | 15 Jan 2027 | G1 | — |
| M2 | ⬜ | 18 Jan 2027 | 5 Feb 2027 | G2 | — |
| M3 | ⬜ | 18 Jan 2027 | 26 Feb 2027 | G3 | — |
| M4 | ⬜ | 1 Mar 2027 | 19 Mar 2027 | G4 | — |
| M5 | ⬜ | 22 Mar 2027 | 2 Apr 2027 | G5 | — |
| M6 | ⬜ | 5 Apr 2027 | 30 Apr 2027 | G6 | — |

Aturan tracker: satu baris per milestone; status hanya boleh naik kalau bukti gate ada di kolom
terakhir (link test/PR/dokumen). Jangan tandai ✅ karena "hampir selesai".

---

## 16. Keputusan terbuka

| ID | Keputusan | Default bila tidak dijawab | Dibutuhkan sebelum |
|---|---|---|---|
| D-01 | Palet: SFS vs navy V3 | **SFS** (v2 tetap) | sekarang |
| D-02 | Peran yayasan | tidak ada di v1.0 | M5 |
| D-03 | Provider VA | pilih yang punya sandbox + rekonsiliasi | 11 Jan 2027 |
| D-04 | Provider WA | yang punya webhook + status kirim | 11 Jan 2027 |
| D-05 | Formula rapor | 35/25/25/15 konfigurabel, disetujui kurikulum | 22 Feb 2027 |
| D-06 | Peer report | BK memutuskan (sudah jadi default BR-06) | M0 |
| D-07 | Retensi log teknis | 90 hari | M6 |
| D-08 | Hosting | VPS untuk pilot | M6 |
| D-09 | Audio Rewind | dibuat sendiri, tanpa lagu komersial | v1.1 |
| D-10 | Cakupan pilot | 1 jurusan, data terbatas | M6 |

---

## 17. Change control

1. Ide baru **tidak** langsung dikerjakan. Tulis di backlog dengan masalah yang diselesaikan.
2. Masuk milestone hanya jika: menutup FR, menutup temuan P0/P1, atau memenuhi gate.
3. Mengubah ruang lingkup = naikkan versi PRD (v2.1, v2.2) + catat di §15.
4. Tidak ada penambahan scope di tengah milestone yang sedang berjalan.
5. Gate yang gagal tidak boleh dilewati; scope milestone dipotong.
6. Satu PR = satu task ID (`T<ms>.<n>`), dan PR harus menyebut ID itu.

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

### 18.2 Dokumen terkait

| Dokumen | Peran |
|---|---|
| `AGENTS.md` | aturan kerja & gaya visual (menang untuk stack/UI) |
| `docs/review-2026-12-05.md` | bukti temuan P0–P2 + penilaian blueprint |
| `docs/PETA-PROYEK.md` | peta teknis & status ringkas |
| `docs/production-readiness.md` | blocker teknis & checklist deploy |
| `docs/master-plan-2026-11-23.md` | rincian fase A–I dan matriks kepemilikan data |
| `docs/pelajaran/` | catatan bug nyata |
