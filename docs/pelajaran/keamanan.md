## 2026-11-23 — pembayaran web
Masalah: `POST /student/invoice/pay` dan `/parent/invoice/pay` tetap melunasi tagihan di produksi.
Penyebab: handler web memanggil `state.PayInvoice` tanpa cek demo; tombol hanya disembunyikan di template.
Perbaikan: guard `!s.cfg.DemoMode` di kedua handler (404) sebelum otorisasi; regresi di `web_payment_guard_test.go`.
Verifikasi: test production 404 dan demo tetap redirect; `go vet` + `go test` hijau.

## 2026-11-23 — batch Fase A/P2
Masalah: CSP mematikan Alpine & konfirmasi inline; magic link dibakar bot lewat GET; error mutasi ditelan.
Penyebab: `script-src` tanpa `unsafe-eval`, konsumsi token di GET, `_ = s.mutateStateDoc` di 40+ handler.
Perbaikan: `unsafe-eval` khusus Alpine + `data-confirm`, magic link GET=konfirmasi/POST=login, semua mutasi memeriksa error, contact rate limit, blob yatim dihapus, submit ujian kosong ditolak, health diminimalkan.
Verifikasi: `TestSecurityHeadersAllowAlpineButBlockInlineScript`, `TestMagicLinkConfirmRequiresPost`, `go vet`/`go test` hijau.

## 2026-11-23 — OTP reversal
Masalah: satu OTP Kepala Sekolah bisa membatalkan banyak transaksi dan tersimpan di ledger/URL.
Penyebab: OTP tidak dihapus setelah dipakai; `reversalApprovalId` memuat OTP; flash memakai query string.
Perbaikan: OTP one-time, referensi approval acak, `otpCode` request dibersihkan, flash tanpa OTP.
Verifikasi: `TestReversalOTPIsSingleUseAndNotPersisted`; `go test ./...` hijau.

## 2026-11-23 — verifikasi publik
Masalah: `/verify` mengirim seluruh surat, kwitansi, dan jurnal PKL ke pengunjung anonim.
Penyebab: handler memuat semua list lalu template merendernya sebagai daftar/tabel.
Perbaikan: hanya kode yang dicari yang di-resolve; tab DUDI memakai kode jurnal, bukan daftar.
Verifikasi: `TestPublicVerifyDudiRendersOnlyRequestedJournal`; daftar global hilang dari template.

## 2026-11-23 — TrustProxy
Masalah: rate limit login bisa di-bypass dengan `X-Forwarded-For` palsu di production.
Penyebab: trust proxy default aktif dan memakai hop pertama header.
Perbaikan: default `false`; saat aktif pakai hop terakhir yang valid sebagai IP klien.
Verifikasi: `TestTrustProxyOffUnlessExplicitlyEnabled`, `TestClientIP*`.

## 2026-11-23 — PUT /api/state
Masalah: merge scoped memakai GetState + PutState sehingga mutasi bersamaan saling menimpa.
Penyebab: read-modify-write di luar transaksi/row lock.
Perbaikan: merge/overwrite dijalankan dalam `UpdateStateAudited` (`SELECT ... FOR UPDATE`) + audit satu transaksi.
Verifikasi: `go vet`/`go test` hijau; jalur DB perlu uji integrasi Postgres (belum ada di CI).

## 2026-11-23 — MFA TOTP akun istimewa
Masalah: kata sandi saja tidak cukup untuk akun yang bisa mengubah keuangan, akun, dan laporan kepsek.
Perbaikan: migrasi 014 (`users.totp_secret`, `users.totp_enabled`), TOTP SHA-1 6 digit/30 detik dengan toleransi ±1 langkah, challenge login sekali pakai di Redis (5 menit, maks 5 percobaan), cookie HttpOnly, enrollment di `/security`, reset MFA oleh Admin TU + cabut sesi, audit `account.mfa_*`.
Verifikasi: vektor RFC 6238, unit challenge single-use/akun nonaktif, E2E Chrome enrollment → login dua langkah → kode salah ditolak → kode benar masuk, reset MFA lewat UI, API `/api/auth/login` + `/api/auth/mfa`.
Catatan: MFA masih opsional; secret tersimpan di kolom `users.totp_secret` dan perlu enkripsi at-rest serta recovery code sebelum diwajibkan.

## 2026-11-23 — MFA wajib, enkripsi secret, recovery code, audit login
Masalah: MFA opsional membuat akun Admin TU/Bendahara/Kepala Sekolah tetap bisa dipakai hanya dengan kata sandi; secret TOTP plaintext; tidak ada pemulihan bila perangkat hilang; sesi dan riwayat login tidak terlihat.
Perbaikan: migrasi `015` (recovery hash + `auth_login_events` append-only); secret TOTP dienkripsi AES-256-GCM dengan `WESMK_MFA_KEY` dan data lama di-re-encrypt saat boot; 10 recovery code ber-hash sekali pakai; peran istimewa dikunci ke `/security` sampai enrollment selesai; `/security` menampilkan sesi aktif, riwayat login, dan audit global untuk Admin TU/Developer.
Verifikasi: round-trip enkripsi/wrong-key/legacy, unit recovery sekali pakai + policy peran, integrasi Postgres (kolom `v1:`, re-encrypt, consume, audit), E2E Chrome wajib MFA → enrollment → recovery code login → kode bekas ditolak → portal terbuka.
Catatan: rotasi `WESMK_MFA_KEY` saat ini membuat secret lama tidak terbaca; reset MFA semua akun atau tambahkan dukungan key-ring sebelum rotasi.

## 2026-11-23 — tugas per kelas
Masalah: siswa bisa mengumpulkan tugas ke kelas lain, setelah tenggat, atau berulang kali.
Penyebab: submission hanya menyimpan judul dan tidak terhubung ke entitas tugas.
Perbaikan: assignment (`id`, kelas, mapel, tenggat), validasi kelas + tenggat di mutation server, satu submission per siswa/tugas, pilihan tugas difilter di portal siswa.
Verifikasi: unit kelas/tenggat/duplikat, E2E Chrome guru buat tugas → siswa unggah → guru nilai 95 → siswa lihat nilai.

## 2026-11-23 — unggah tugas siswa
Masalah: form tugas hanya mengirim nama berkas palsu, sementara UI menjanjikan PDF maksimal 10 MB.
Penyebab: handler tugas belum memakai `document_blobs` dan hanya memanggil mutasi state.
Perbaikan: multipart 10 MB, validasi magic bytes PDF/JPG/PNG, blob server-side, metadata blob di submission, akses guru hanya ke berkas tugas (bukan dokumen identitas), hapus blob yatim saat mutasi gagal.
Verifikasi: unit metadata/penolakan blob kosong, E2E Chrome upload → guru melihat berkas → nilai 91 tersimpan, `go vet`/`go test` hijau.

## 2026-11-23 — PIN supervisor DUDI
Masalah: PIN DUDI tercetak di halaman publik, bocor di pesan error, dan endpoint approval bisa di-brute force.
Penyebab: hint literal di template, error menyertakan PIN benar, PIN plaintext di `app_state` dan payload siswa.
Perbaikan: hint dihapus, error generik, PIN di-hash (legacy di-upgrade), redaksi di `ScopedView`/`StaffView`, rate limit 20/10 menit.
Verifikasi: test hashing, error tanpa kebocoran, redaksi payload, dan render template tanpa PIN; `go test ./...` hijau.

## 2026-12-05 — gerbang ujian hanya di UI
Masalah: siswa menunggak tetap bisa memulai ujian lewat `POST /api/learning/exam/start`; tombol hanya disembunyikan, dan timer mulai otomatis saat halaman dibuka.
Penyebab: handler tidak memeriksa tagihan/dispensasi, dan `hx-trigger="load"` di kiosk memulai sesi tanpa aksi siswa.
Perbaikan: `state.ExamEligible` jadi satu-satunya definisi (semua tagihan lunas atau dispensasi aktif), dipakai handler dan badge UI; timer mulai saat tombol "Masuk Layar Penuh & Mulai Ujian" diklik; presensi tanpa record tidak lagi menampilkan HADIR 06:48.
Verifikasi: 6 test eligibility (tanpa tagihan, lunas, sebagian, dispensasi aktif/kedaluwarsa, siswa tidak dikenal); `go vet ./...` dan `go test ./...` hijau.

## 2026-12-05 — OTP deterministik & seed di produksi
Masalah: OTP reversal kepala sekolah dihitung dari `UnixNano`, sehingga bisa diprediksi dari waktu permintaan; OTP juga disimpan di daftar permintaan. Database kosong selalu di-seed data demo, termasuk di produksi.
Penyebab: generator memakai jam, bukan entropi; `loadOrSeedState` tidak memeriksa environment.
Perbaikan: OTP dari `crypto/rand` (6 digit, TTL 5 menit, sekali pakai), `otpCode` tidak lagi disimpan di request; produksi mengembalikan state kosong dan gagal keras bila state rusak, bukan men-seed demo.
Verifikasi: test OTP single-use tetap hijau; `go vet ./...` dan `go test ./...` hijau.

## 2026-12-05 — klaster laporan perundungan dikarang
Masalah: setiap laporan langsung dianggap 12 pelapor dengan hash klaster acak, dan UI menampilkan "12 Pelapor"; pesan sukses mengklaim laporan "dienkripsi" padahal tidak.
Penyebab: nilai contoh dipindah ke jalur tulis, bukan hanya data demo.
Perbaikan: hapus `distinctClusterCount`/`reporterClusterHash` dari laporan baru, UI menampilkan lokasi & waktu, copy tidak lagi mengklaim enkripsi (menyusul FR-BLY-03).
Verifikasi: `go vet ./...` dan `go test ./...` hijau; laporan baru tidak lagi punya angka klaster.

## 2026-12-05 — check-in PKL mengarang lokasi
Masalah: `POST /student/pkl/checkin` mengirim 0,0 lalu server mengganti dengan koordinat dekat mitra, menandai EXIF terverifikasi dan selfie Unsplash; merge klien juga menerima log PKL buatan siswa.
Penyebab: jalur tulis memakai nilai contoh agar demo selalu "berhasil".
Perbaikan: endpoint membaca `lat`/`lng` asli dari browser, menolak koordinat kosong/di luar rentang, memakai penempatan milik siswa (ambigu = `ErrUnavailable`), menghitung jarak di server, tidak mengklaim EXIF/selfie; `pklAttendanceLogs` dihapus dari `MergeOwned`.
Verifikasi: test koordinat kosong, dalam/luar radius, penempatan siswa, ambigu, dan merge klien ditolak; `go vet ./...` dan `go test ./...` hijau.

## 2026-12-06 — dua intent bayar berbagi ID
Masalah: dua intent yang dibuat pada nanodetik yang sama memakai `pi-<UnixNano>` yang identik, sehingga callback kedua menemukan intent pertama dan bisa dianggap "sudah dibayar".
Penyebab: ID intent hanya dari jam, tanpa entropi.
Perbaikan: tambah sufiks acak pada ID intent; callback kini juga mencocokkan `provider_ref`, nominal, dan status tagihan.
Verifikasi: `TestPaymentCallbackRejectsDuplicateProviderRef`; `go vet ./...` dan `go test ./...` hijau.

## 2026-12-06 — kas menerima kelebihan bayar
Masalah: `RecordCashPayment` menerima nominal melebihi sisa tagihan; tagihan di-clamp ke `finalAmount` tetapi ledger mencatat nominal penuh, sehingga `SUM(ledger) != paidAmount`.
Penyebab: hanya validasi `amount > 0`, tanpa batas sisa tagihan.
Perbaikan: tolak nominal di atas sisa dan tagihan yang sudah lunas; rekonsiliasi harian membandingkan ledger vs `paidAmount` dan memberi alert lewat log, audit, serta metrik.
Verifikasi: `TestCashPaymentRejectsOverpay`, `TestReconcileLedgerFindsAllDifferences`; `go vet ./...` dan `go test ./...` hijau.

## 2026-12-07 — reset demo & aksi guru lintas kelas
Masalah: tombol/endpoint reset menulis data demo embedded di produksi (blob demo vs tabel keuangan asli), dan beberapa aksi guru (bulk ACC PKL, nilai esai/sikap, reset/tiket ujian) menerima siswa mana pun; nilai esai rusak tersimpan 0.
Perbaikan: reset ditolak saat `WESMK_ENV=production` dan tombolnya disembunyikan; aksi guru dibatasi ke kelas yang diampu, skor divalidasi 0–100, bulk reset tidak lagi menganggap pilihan kosong sebagai "semua".
Verifikasi: `TestDemoResetAPIIsBlockedInProduction`, `TestDemoResetFormIsBlockedInProduction`; `go vet ./...` dan `go test ./...` hijau.

## 2026-12-07 — skor CBT bisa diisi nomor soal karangan
Masalah: `examQuestionFor` memetakan nomor soal yang tidak ada ke soal lain lewat modulo, jadi form yang dimanipulasi bisa mengirim kunci tambahan dan tetap dinilai.
Perbaikan: nomor tak dikenal kini menghasilkan `nil` (jawaban diabaikan), penilaian dibatasi ke mapel ujian aktif, dan kewenangan guru dipisah: presensi per slot hari ini vs penilaian/PKL per kelas yang diampu.
Verifikasi: `TestSubmitExamIgnoresUnknownQuestionNumbers`, `TestSubmitExamScoresOnlyTheActiveSubject`; `go vet ./...` dan `go test ./...` hijau.

## 2026-12-10 — Admin TU bisa naik jadi Kepala Sekolah
Masalah: `POST /admin/account/role` dan `account/create` menerima `headmaster`/`developer`, dan reset sandi/MFA/nonaktif/cabut sesi bisa menyasar akun privileged — satu akun TU cukup untuk mengambil alih sekolah.
Perbaikan: `mayGrantRole` (peran istimewa hanya oleh Kepsek/Developer) + `canManageAccount` pada reset sandi, reset MFA, ubah status, dan cabut sesi.
Verifikasi: `go vet ./...` dan `go test ./...` hijau; review alur handler admin.

## 2026-12-10 — wewenang ujian lintas guru
Masalah: `MassUnlockProctor` membuka SEMUA sesi CBT se-sekolah dan menulis alasan karangan "Kendala WiFi Lab Teratasi"; `DeleteExamQuestion` menghapus soal guru lain karena pemilik soal tidak pernah disimpan.
Perbaikan: mass unlock hanya menyentuh siswa di kelas yang diampu hari itu (via `TeacherCanManageClassroom`) + audit + tanpa alasan karangan; soal menyimpan `teacherId`, hapus ditolak untuk non-pemilik (legacy tanpa pemilik tetap bisa dibersihkan).
Verifikasi: `TestMassUnlockProctorOnlyListedStudents`, `TestDeleteExamQuestionOnlyOwner`; `go vet` + `go test` hijau.

## 2026-12-10 — kode pelacakan laporan di URL
Masalah: pesan sukses mengirim kode pelacakan lewat query string `flash=`, jadi kredensial pelapor anonim masuk access log dan riwayat browser; endpoint balasan pelapor juga tidak punya form sama sekali.
Perbaikan: halaman konfirmasi `pages.PeerReportReceived` menampilkan kode sekali di body + form balasan anonim (CSRF seed `verify`), bukan redirect berisi kode.
Verifikasi: `templ generate`, `go build ./...`, `go vet ./...`, `go test ./...` hijau.

## 2026-12-10 — kepala sekolah memegang kunci jawaban & PIN mitra
Masalah: `StaffView` mengembalikan snapshot penuh lebih awal untuk `headmaster`, sehingga seluruh blok redaksi terlewati: kunci jawaban, rubrik esai, PIN supervisor DUDI, dan teks keluhan peribadi ikut ke view model; detail laporan perundungan juga tampil penuh.
Perbaikan: snapshot tetap penuh tetapi melewati redaksi yang sama (OTP milik kepsek sendiri tetap ada), dan portal kepsek hanya menampilkan status laporan tanpa identitas/narasi/utas.
Verifikasi: `TestHeadmasterViewRedactsCredentialsButKeepsOwnOTP`; `go vet` + `go test` hijau.

## 2026-12-10 — pelanggaran & validasi jurnal berdasarkan nama
Masalah: `AddManualViolation` mencari siswa lewat `fullName` (dua siswa senama = poin masuk ke orang yang salah, tanpa cara memperbaiki), dan `UpdateLeaderValidation` bisa dipanggil siswa mana pun lalu menimpa status satu kelas; form-nya hanya input nama bebas.
Perbaikan: form memakai `<select name="student_id">` dari daftar siswa; mutasi menerima ID dan mengambil nama dari record; validasi jurnal hanya untuk `isKetuaKelas`/`isSekretaris`; pencatatan pelanggaran diaudit (`violation.add`).
Verifikasi: `TestAddManualViolationLinksRealStudentID`, `TestAddManualViolationRejectsUnknownStudent`, `TestUpdateLeaderValidationRequiresClassLeader`; `templ generate`, `go vet`, `go test ./...` hijau.

## 2026-12-10 — wewenang pengawas ujian memakai jadwal harian
Masalah: filter mass unlock memakai `TeacherCanManageClassroom` (jadwal hari itu), sehingga pengawas ujian yang bukan guru kelas pada jam tersebut tidak bisa membuka peserta; kepemilikan tugas juga masih dicocokkan lewat nama guru.
Perbaikan: mass unlock memakai `teacherManagedClassIDs` + `studentInManagedClasses` (`TeacherTeachesClassroom`, kelas yang diampu semester ini); assignment menyimpan `teacherId` dan `teacherOwnsTask` memakai ID (fallback nama hanya untuk data lama).
Verifikasi: `go build ./...`, `go vet ./...`, `go test ./...` hijau.

## 2026-12-10 — izin orang tua langsung mengubah presensi
Masalah: `CreateParentLeaveRequest` menulis presensi (status TERCATAT) tanpa persetujuan siapa pun, dan `MergeOwned` masih menerima perubahan presensi dari snapshot ortu lewat `PUT /api/state`, jadi izin retroaktif bisa menghapus ALPA.
Perbaikan: permohonan disimpan `MENUNGGU`; hanya `DecideParentLeave` (piket, `/piket/leave/decision`) yang menulis presensi, dalam satu transaksi; jalur merge presensi untuk ortu dihapus; keputusan diaudit.
Verifikasi: integrasi `portal_ops` (status `MENUNGGU`), `TestMergeOwnedParentLeaveAndConsultation` (presensi tidak berubah), `templ generate`, `go vet`, `go test ./...` hijau.

## 2026-12-10 — MergeOwned menerima snapshot saat state kosong
Masalah: `MergeOwned` mengembalikan `incoming` apa adanya bila dokumen server kosong; satu-satunya penghalang ada di handler HTTP, jadi pemanggil baru bisa mewarisi celah "browser mengisi data sekolah".
Perbaikan: state kosong kini menghasilkan error; admin import tetap satu-satunya jalur inisialisasi.
Verifikasi: `TestMergeOwnedRejectsEmptyState`, vet + test hijau.

## 2026-12-10 — izin harian menimpa presensi per mata pelajaran
Masalah: `DecideParentLeave` meng-update semua baris presensi pada tanggal izin dan `UpsertStudentAttendance` memilih baris terbaru, keduanya tanpa memandang `schedule_id`, sehingga kehadiran nyata di satu jam pelajaran berubah jadi IZIN/SAKIT.
Perbaikan: kedua jalur hanya menyentuh baris harian (`schedule_id = ''`); baris per-jadwal milik guru mapel tidak pernah ditimpa.
Verifikasi: `TestDayLevelAttendanceKeepsLessonRows` di Postgres nyata (gagal saat filter dihapus, hijau setelah dipulihkan), seluruh `./internal/store` hijau.

## 2026-12-10 — callback pembayaran ditolak tanpa jejak
Masalah: `updateState` hanya mengaudit mutasi yang berhasil; settlement yang ditolak (intent tidak ada/kedaluwarsa) hilang tanpa catatan padahal uangnya sudah masuk di gateway.
Perbaikan: callback menulis sendiri lewat `UpdateStateAudited`, dan kegagalan dicatat sebagai `payment.callback.rejected` berisi intent, referensi, nominal, dan alasan.
Verifikasi: `TestPaymentCallbackRejectionIsAudited` + `TestPaymentCallbackSettlesPendingIntentOnce` (replay tidak menambah ledger) di Postgres nyata.

## 2026-12-10 — PIN kasir tanpa batas percobaan
Masalah: `ExecuteReversal` sudah dibatasi 10 percobaan/10 menit, tetapi `POST /treasurer/cash-payment` menerima PIN 6-digit berulang tanpa batas sehingga bisa ditebak; alas an reversal juga diterima parameter tapi tidak pernah disimpan.
Perbaikan: kegagalan PIN dihitung per akun bendahara (blokir setelah 5 gagal, reset saat berhasil); reversal wajib alasan dan menyimpannya sebagai `reversalReason`, serta menautkan `reversalApprovalId` ke id permintaan.
Verifikasi: `TestReversalRequiresReasonAndLinksRequest`, uji hidup 5 PIN salah lalu percobaan ke-6 diblokir (counter Redis 5), pembayaran benar tetap lolos dan counter dihapus.

## 2026-12-10 — submit CBT tanpa start server
Masalah: `SubmitExamForSubject`/`SubmitQuiz` hanya memeriksa deadline/timer bila sesi start ada, sehingga `POST /api/learning/exam/submit` langsung melewati gerbang kelayakan (tunggakan/dispensasi) dan jendela 90 menit.
Perbaikan: submisi mensyaratkan sesi start server (`state.ErrNotStarted`), dipetakan ke 403 dengan pesan jelas; hasil submit tetap idempoten (replay mengembalikan skor pertama).
Verifikasi: `TestSubmitExamRequiresServerStart`, `TestSubmitQuizRequiresServerStart`, uji hidup: submit tanpa start → 403 "Sesi belum dimulai di server..."; start → 403 "ada tagihan belum lunas".

## 2026-12-10 — nomor surat resmi bentrok
Masalah: `CreateOfficialLetter` memakai `100 + now.UnixNano()%899` untuk nomor dan `%04d` untuk id, jadi dua surat dalam tahun yang sama bisa bernomor sama dan id bentrok.
Perbaikan: nomor diambil dari urutan register per tahun (`nextLetterSequence`), id acak 8 byte; handler menolak jenis surat/nama siswa kosong.
Verifikasi: `TestOfficialLetterNumbersAreUniquePerYear`; uji hidup dua surat berurutan → `421.5/459/...` lalu `421.5/460/...` dengan id berbeda, field kosong → flash danger.

## 2026-12-10 — dispensasi ujian tanpa alasan nyata
Masalah: `GrantDispensation` mengganti alasan kosong dengan kalimat default ("Komitmen Cicilan..."), jadi dispensasi pembuka gerbang ujian tercatat atas dasar yang tidak pernah ditulis petugas.
Perbaikan: alasan wajib >=5 karakter dan pejabat pemberi wajib diketahui; id `disp-` memakai hex acak; form memakai placeholder, bukan nilai terisi.
Verifikasi: `TestGrantDispensationRequiresWrittenReason`; uji hidup: alasan kosong → flash danger, alasan nyata tersimpan apa adanya di `reasonCategory`.

## 2026-12-10 — heartbeat kiosk tidak ditegakkan
Masalah: `RecordExamHeartbeat`/`ExamHeartbeatStale` hanya mencatat, tidak pernah dipanggil di jalur tulis; menutup halaman atau mematikan JS tetap bisa mengirim jawaban.
Perbaikan: start mengikat sesi proctor + heartbeat, submit ditolak (`ErrKioskStale`, 409) bila beat terakhir >60 dtk, dan heartbeat yang balik setelah jeda >90 dtk otomatis LOCKED + alasan + token buka guru.
Verifikasi: `TestSubmitExamRejectsStaleKiosk`, `TestHeartbeatGapLocksSession`, `TestStartExamBindsLiveKioskSession`; uji hidup: start → diam 65 dtk → submit 409; diam 95 dtk → status LOCKED "terputus 95 detik", submit 403.

## 2026-12-10 — bank soal terkirim utuh ke siswa
Masalah: `examQuestions` seluruh mapel dikirim ke view siswa (kunci sudah diredaksi), jadi soal sesi berikutnya bisa dibaca/difoto sebelum sesinya dibuka.
Perbaikan: `state.VisibleExamQuestions` hanya meloloskan soal mapel dengan jadwal `READY` (plus baris legacy tanpa `subjectName`); dipakai oleh `/api/state` dan builder kiosk. Tanpa jadwal terbit, perilaku lama dipertahankan agar bank tidak kosong.
Verifikasi: `TestVisibleExamQuestionsHidesUnopenedSession`; kiosk live tetap menampilkan soal sesi READY setelah perubahan.
