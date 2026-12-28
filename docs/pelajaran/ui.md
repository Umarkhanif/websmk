## 2026-10-25 — ui
Masalah: repo punya React prototype + Go templ HTMX berdampingan.
Penyebab: frontend lama tidak dipakai server.
Perbaikan: hapus src/Vite/tsconfig/package.json, server pakai templ/HTMX.
Verifikasi: `go build ./...`, `go test ./...`, login 200.

## 2026-10-26 — cbt-mobile-anticheat
Masalah: UI ujian CBT menduplikasi sidebar di bawah kartu soal pada HP & rawan dicurangi via beralih app / split-screen.
Penyebab: Desain awal desktop-only tanpa Bottom Sheet modal serta deteksi fokus hanya mengandalkan event window blur standar.
Perbaikan: Sembunyikan sidebar di layar <1024px, buat Bottom Sheet navigasi soal, dan pasang sensor visibility/pagehide/split-screen multi-tier.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, HTTP 200 OK.

## 2026-10-26 — exam-lobby-schedule
Masalah: Ruang persiapan ujian kosong melompong di HP & hanya punya 1 tombol statis tanpa jadwal multi-sesi.
Penyebab: Ketiadaan struktur jadwal multi-sesi harian & pembeda visual status ujian per mapel.
Perbaikan: Buat kartu jadwal mapel responsive dengan 4 status visual (Bisa Dikerjakan, Selesai, Menunggu Sesi, Belum Dibuka).
Verifikasi: `templ generate`, `go test ./...`, HTTP 200 OK.

## 2026-10-26 — mystery-orb-reveal
Masalah: Siswa membutuhkan visualisasi gamifikasi nilai rata-rata ujian bertahap yang interaktif.
Penyebab: Nilai ujian sebelumnya langsung muncul tanpa suspense atau umpan balik emosional.
Perbaikan: Buat mystery orb lingkaran 2-tahap klik dengan 4 tingkatan aura cahaya (Stellar Jade, Emas, Biru, Hijau).
Verifikasi: `templ generate`, `go test ./...`, HTTP 200 OK.

## 2026-10-26 — mystery-orb-lock-breakdown
Masalah: Lingkaran rata-rata bisa dibuka saat belum semua mapel selesai & tester mengotori tampilan.
Penyebab: `AllExamsGraded` hanya mengecek mapel 1 & JS tidak mengecek `data-unlocked`.
Perbaikan: Hapus tester box, kunci ketat orb jika belum selesai dinilai, dan buat rincian nilai per mapel dengan opsi sembunyikan nilai setelah orb terbuka.
Verifikasi: `templ generate`, `go test ./...`, HTTP 200 OK.

## 2026-10-27 — mystery-orb-2stage-spin
Masalah: Orb masih bisa dibuka karena cache browser aset lama & ikon gembok tidak diinginkan user.
Penyebab: Header cache 1 jam tanpa query versioning pada app.js/css serta icon gembok menggantikan tanda tanya.
Perbaikan: Kembalikan simbol permanen ?, pasang cache-busting v=20261027b, nolkan nilai rata-rata jika belum selesai dinilai, dan terapkan alur klik 1 berputar sedikit warna & klik 2 baru berwarna penuh.
Verifikasi: `templ generate`, `go test ./...`, HTTP 200 OK.

## 2026-10-28 — cbt-multisubject-rapor-anticheat
Masalah: Ruang ujian siswa terkunci setelah 1 mapel dikumpulkan meski masih ada mapel belum selesai, dan kartu nilai rata-rata berada di ruang persiapan.
Penyebab: Flag `examSubmitted` bersifat global per siswa tanpa melacak progres per ID mapel (`exam-sch-01/02/04`), serta strike anti-curang belum tersimpan per peringatan di server.
Perbaikan: Pindahkan kartu rata-rata ujian ke menu Rapor, buka otomatis mapel berikutnya yang belum selesai, sederhanakan teks UI, dan simpan setiap strike anti-curang ke server + blur soal sebelum layar penuh.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, HTTP 200 OK.

## 2026-10-28 — ui-design-simplification-all-portals
Masalah: Teks pada portal bendahara, kesiswaan, piket, admin TU, dan kepala sekolah terlalu padat dan bertele-tele.
Penyebab: Frasa deskripsi teknis panjang di judul halaman, tombol, dan kartu stat.
Perbaikan: Sederhanakan teks dan rapikan tata letak responsif (.grid-2, .grid-4, .dashboard-grid) di seluruh berkas portal.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, HTTP 200 OK di semua portal.

## 2026-10-29 — form-ux-declutter-info-bubble
Masalah: Desain form kaku seperti boilerplate generik dan teks petunjuk statis membuat tampilan berantakan.
Penyebab: Input flat dengan focus ring OS, dropdown mentah, serta paragraf penjelasan permanen di bawah label.
Perbaikan: Buat komponen InfoBubble (`!`) popover interaktif, rapikan `.field-head` & label, perhalus fokus kontrol & tombol berkedalaman di `app.css`.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, HTTP 200 OK.

## 2026-10-30 — info-bubble-viewport-clipping
Masalah: Popover petunjuk (!) terpotong di tepi kanan layar atau kartu.
Penyebab: .info-bubble-content memakai `left: 0`, membuat popover melebar ke kanan keluar dari viewport.
Perbaikan: Alihkan ke `right: 0; left: auto;`, beri panah penunjuk atas, dan auto-clamp di `app.js`.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, HTTP 200 OK.

## 2026-10-30 — proctor-exam-reset-and-bug-tracker
Masalah: Pengawas CBT belum memiliki kontrol reset ujian siswa/lab dan belum ada portal pelaporan bug untuk pengembang.
Penyebab: Ketiadaan endpoint reset & audit trail reset CBT di state serta tidak tersedianya peran developer internal.
Perbaikan: Tambahkan reset ujian individu & bulk di live proctoring beserta audit log, buat form `/contact` terintegrasi, dan hadirkan portal peran `developer` (`developer.admin`).
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, HTTP 200 OK di `/contact`, `/teacher/exam-control`, dan `/developer/dashboard`.

## 2026-11-27 — templ-raw-dalam-script-tag
Masalah: `@templ.Raw(...)` di dalam `<script>` dirender literal, bukan JSON.
Penyebab: templ memperlakukan isi `<script>` sebagai teks mentah, tidak mengevaluasi sintaks `@`.
Perbaikan: Bungkus seluruh tag: `@templ.Raw("<script ...>" + json + "</script>")`.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, output render diperiksa.

## 2026-11-28 — landing-terlewati-saat-demo-noauth
Masalah: Dengan `WESMK_DEMO_NOAUTH=true`, `/` dan `/login` langsung 302 ke dashboard peran sehingga landing page tidak pernah tampil.
Penyebab: `attachAuth` menempelkan user demo ke semua path, termasuk halaman publik.
Perbaikan: Halaman tamu (`/`, `/contact`, `/verify*`) tidak lagi memakai user demo, sesi nyata selalu diutamakan, dan tautan portal di landing tetap membuka portal demo.
Verifikasi: `go vet ./...`, `go test ./...`; mode demo `/` 200 landing, `/login?tab=staff` 302 ke `/teacher/dashboard` 200.

## 2026-11-28 — wordmark-landing-hardcoded
Masalah: Kartu brand landing menampilkan "SMK Cendekia Nusantara" (sisa sekolah fiksi) padahal judul dan isi halaman memakai nama sekolah asli.
Penyebab: Wordmark 3 baris ditulis hardcoded di `home.templ`, tidak mengikuti `WESMK_SCHOOL_NAME`.
Perbaikan: `ui.SchoolLines()` memecah `SchoolName()` jadi 3 baris; templ merender hasilnya.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`; render `/` menunjukkan "SMK / Negeri 1 / Rekayasa".

## 2026-11-28 — logout-kembali-ke-login
Masalah: Setelah "Keluar dari portal", pengunjung mendarat di `/login` (dan di mode demo `/login` langsung memantul ke portal lagi), jadi landing page tidak pernah terlihat.
Penyebab: `handleLogoutForm` mengarahkan ke `/login`, bukan halaman publik.
Perbaikan: Logout sekarang redirect ke `/` (landing page).
Verifikasi: `go vet ./...`, `go test ./internal/httpapi/...`; POST `/logout` → 303 `/`, GET `/` → 200 landing.

## 2026-11-28 — kartu-logo-pakai-lambang-png
Masalah: Kartu logo landing memakai emblem SVG kecil + tiga baris wordmark, padahal situs acuan hanya menampilkan lambang tanpa teks; PNG logo baru juga 404 walau filenya ada di `assets/images`.
Penyebab: Aset gambar di-embed lewat pola `images/*.jpg` saja, dan `handleUIAsset` hanya mengizinkan ekstensi `.jpg` di bawah `images/`.
Perbaikan: Tambah `images/*.png` ke `//go:embed`, izinkan `.png` dengan `Content-Type: image/png`, lalu ganti isi `.sf-brandcard` dengan satu `<img>` lambang (600×542, `object-fit: contain`) tanpa wordmark.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`; `/ui-assets/images/logo-crest.png` 200 `image/png`, kartu 270×240 dengan gambar 234×208, mobile lambang 46px.

## 2026-11-28 — slide-hero-keluar-border
Masalah: Saat slider hero berganti gambar, gambar lama masih terlihat menonjol di area sudut kiri-bawah (seperti keluar dari border melengkung).
Penyebab: `border-radius: 0 0 0 300px` dipasang di tiap `.sf-slide`, bukan di container; saat track bergeser, slide yang sedang tampil tidak lagi sejajar dengan sudut sehingga potongannya ikut bergeser.
Perbaikan: Radius dipindah ke `.sf-hero` (yang sudah `overflow: hidden`), radius di `.sf-slide` dan `.sf-hero-overlay` dihapus, dan breakpoint 900px memakai radius 150px di `.sf-hero` langsung.
Verifikasi: `templ generate`, `go vet ./...`; animasi dibekukan di tengah transisi (delay -3.75s, paused) → track `matrix(... -1360, 0)` dan sudut hero tetap terpotong rapi di desktop & mobile.

## 2026-11-28 — kartu-logo-teks-terpotong
Masalah: Setelah kartu logo hanya memakai lambang, teks "SMK / ENGINEERING FOR A BRIGHTER FUTURE" di bawah lambang hilang dari halaman.
Penyebab: PNG `logo-crest.png` dipotong hanya pada area lambang (y 97–839), bukan seluruh konten file asal (y 97–1090).
Perbaikan: PNG dibuat ulang dari file asal dengan bbox seluruh konten + margin 8px (720×799), templ memakai `width="720" height="799"`, dan `object-fit: contain` mengecilkannya agar lambang + teks muat dalam kartu (tinggi mobile 52px).
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`; `/ui-assets/images/logo-crest.png` 200 `image/png` 458087 byte; kartu desktop 270×240 berisi gambar 234×208, mobile gambar 46.8×52.

## 2026-11-28 — header-scroll-diblokir-csp
Masalah: Header landing tidak menempel atau berbayang saat digulir, tanpa pesan galat apa pun di antarmuka.
Penyebab: Skrip inline di `home.templ` diblokir CSP `script-src 'self' 'unsafe-eval'`, sehingga listener scroll tidak pernah terpasang.
Perbaikan: Logika dipindah ke `app.js` (toggle `is-scrolled` pada `[data-header]`); templ hanya menyisakan markup.
Verifikasi: Playwright 1440/1024/390 → `#header-area` tetap di top 0, tinggi konstan 101px, kelas `is-scrolled` muncul setelah scroll.

## 2026-11-28 — selektor-footer-menimpa-logo
Masalah: Merek footer menumpuk vertikal dan pil sosial kehilangan padding setelah tautan footer dirapikan.
Penyebab: `.sf-footer a { display:block; padding:4px 0 }` menimpa `.sf-logo` dan `.sf-social a` karena selektornya terlalu luas.
Perbaikan: Aturan dipersempit menjadi warna saja; tata letak dipindah ke `.sf-footer .sf-logo` dan `.sf-footer-cols a`.
Verifikasi: `display:inline-flex` pada logo, mark 46px dan teks sejajar mendatar; pil sosial kembali `padding: 0 10px`.

## 2026-11-28 — kartu-program-hanya-hover
Masalah: Detail kartu program tidak pernah muncul di ponsel karena interaksi hanya tersedia pada `:hover`.
Penyebab: Gaya reveal hanya didefinisikan untuk `:hover`, sementara layar sentuh tidak memiliki keadaan hover yang stabil.
Perbaikan: `@media (hover: none)` menampilkan detail secara permanen dan menumpuk kartu tanpa memotong teks.
Verifikasi: Playwright 390px `hasTouch` → teks kartu terbaca penuh dan tidak ada luapan horizontal.

## 2026-11-28 — kartu-program-terpotong-saat-hover
Masalah: Tombol "Lihat layanan" terpotong di tepi bawah kartu program saat overlay hover muncul.
Penyebab: Rasio tetap `650/488` + `overflow: hidden` mengunci tinggi kartu 175–205px, sedangkan isi overlay butuh hingga ~320px pada 4 kolom.
Perbaikan: `@media (min-width: 1081px)` memakai grid + `aspect-ratio: auto` agar isi overlay menentukan tinggi kartu; blok `hover: none` tetap menang di layar sentuh.
Verifikasi: Playwright 1440/1280/1200/1120/1081 → sela tombol 22–36px tanpa luapan; 1024/390 tetap memakai tata letak lama.

## 2026-12-02 — landing/logo-corner
Masalah: blok putih logo yang menggantung di hero sempat dibuang karena disangka sudut hero; saat dipasang ulang kartunya tertimpa slide.
Penyebab: bagian putih dipasang sebagai `#header-area::after`, pseudo-element header tetap di bawah `.sf-hero` yang punya `isolation: isolate`.
Perbaikan: gambar blok putih pakai `.sf-hero::before`, logo tetap di header (`z-index: 1`), tombol "Jeda sorotan" dipindah ke kanan atas agar tidak menimpa teks logo.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...`, screenshot 1440/1920/390.
Catatan: begitu caption hero diposisikan absolut penuh hero, `right`/`left` 24px di <=900px wajib — tanpa itu teks menembus tepi layar HP.

## 2026-12-04 — kartu-fitur-dan-statistik
Masalah: Kartu fitur jadi portrait dan judulnya menimpa blok warna; statistik 3 item punya track kosong dan label tidak sejajar.
Penyebab: Panel hover relatif menentukan tinggi kartu (bukan rasio 650/488), dan `repeat(auto-fit, minmax(180px,1fr))` membuat 5 track untuk 3 item.
Perbaikan: Kartu 4-up dipaksa rasio 650/488 dengan hover absolut, blok warna diberi padding container, `text-wrap: balance` untuk judul, dan grid statistik memakai kolom implisit 1fr + label rata bawah.
Verifikasi: CDP 1500/1920 → kartu 270×202, statistik 3×373px label sejajar; 390px `scrollWidth == clientWidth`.

## 2026-12-04 — kartu-450-dan-lebar-kontainer
Masalah: Kartu 4-up dibuat lanskap 650/488 dan kontainer 1180px, padahal referensi memakai kartu portrait tinggi tetap 450px dengan kontainer 1290px.
Penyebab: Salah membaca `.card-subtemplate` (height:450px) dan menganggap hover panel harus menentukan tinggi kartu.
Perbaikan: Kartu `height:450px` + hover absolut terpusat, kontainer bertingkat 1290/1110/930/690/510, heading 60px, intro 24px, statistik 80px teal.
Catatan: padding horizontal section membuat `100% - 90px` terpotong dua kali; padding sisi dipindah ke wrapper.
Verifikasi: CDP 1500/1280/1080/950/760 → wrap 1290/1110/930/690/510, hero 1420×650 lalu 950×380, kartu 300/255/450/690.

## 2026-12-05 — kode pass gerbang yang tidak pernah divalidasi
Masalah: setiap log gerbang membuat kode acak "PASS-…" lalu menampilkannya sebagai "Kode Pass"/hash, padahal tidak ada kartu atau QR yang divalidasi.
Perbaikan: kode tidak lagi dibuat/ditampilkan; kolom di tabel gerbang dan field `QrPassHash` dihapus. QR asli menyusul v1.1.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...` hijau.

## 2026-12-05 — jadwal ujian hardcode di builder
Masalah: daftar 4 mapel ujian, nilainya, dan nama guru ditulis di `ui_builder.go`; siswa melihat jadwal yang tidak pernah dipublikasikan sekolah.
Perbaikan: jadwal dibaca dari `examSchedules`; status SUBMITTED/skor dari `examSubmissions`; tautan kiosk hanya untuk status READY; tanpa data tampil pesan kosong dan tombol mulai disembunyikan.
Verifikasi: `go test ./internal/httpapi` (3 test baru), `templ generate`, `go vet`/`go test` hijau.

## 2026-12-06 — sisa UI mock: Rewind dan klaim verifikasi klaster
Masalah: tab `rewind` masih bisa dibuka lewat URL dan JS-nya hidup; halaman disiplin mengklaim laporan "diverifikasi otomatis dari beberapa klaster".
Perbaikan: blok Rewind + `initRewindSlides` dihapus; judul jadi "Laporan Perundungan Masuk" dengan keterangan bahwa verifikasi otomatis belum ada.
Verifikasi: `templ generate`, `go vet`, `go test ./...` hijau.

## 2026-12-06 — templ `hidden={kondisi}` tetap menyembunyikan elemen
Masalah: `hidden={ inv.VANumber == "" }` menghasilkan atribut `hidden="false"`; di HTML kehadiran atribut boolean sudah berarti tersembunyi, jadi instruksi VA tidak pernah tampil untuk tagihan yang sudah punya VA.
Perbaikan: pakai sintaks boolean templ `hidden?={ kondisi }` agar atribut hanya ditulis saat true.
Verifikasi: tes `internal/ui/components` (3 kasus) + `go vet`/`go test ./...` hijau.

## 2026-12-07 — data karangan di form BKK dan landing
Masalah: form BKK Admin prefill gaji/jurusan contoh, landing menampilkan berita bertanggal dan testimoni fiktif, dan verifikasi berkas tetap mengklaim sukses saat `doc_id` tidak ada.
Perbaikan: nilai contoh jadi placeholder; bagian berita/testimoni dihapus (nav diarahkan ke verifikasi); `VerifyStudentDoc` mengembalikan `ErrNotFound`; lamaran BKK admin kini tampil.
Verifikasi: `templ generate -check`, `go vet ./...`, `go test ./...` hijau.

## 2026-12-07 — tab portal asing dan "pilih semua" pengawas
Masalah: URL tab yang tidak ada (mis. `/teacher/foo`) merender kerangka portal kosong, dan centang "Pilih Semua" di tabel pengawas mengunci 4 ID siswa demo sehingga reset massal tidak mengenai peserta nyata.
Perbaikan: `roleTabExists` mengembalikan halaman 404 untuk tab asing; ekspresi Alpine dibangun dari `StudentID` peserta yang benar-benar tampil; tautan langkah piket diarahkan ke papan piket sendiri.
Verifikasi: `templ generate -check`, `go vet ./...`, `go test ./...` hijau.

## 2026-12-07 — bank soal dan navigasi HP
Masalah: bank soal menulis semua soal ke mapel AIJ/KD-3.4 karangan, dan bottom nav hanya memuat 3 menu sehingga Ujian CBT murid tersembunyi di drawer.
Perbaikan: soal memakai mapel dari jadwal ujian guru + KD yang diisi; pilihan mapel tampil di tabel; bottom nav memuat 4 menu utama sebelum "Lainnya".
Verifikasi: `TestAddExamQuestionKeepsTeacherSubject`, `templ generate -check`, `go vet ./...`, `go test ./...` hijau.

## 2026-12-10 — tab asing pada /piket dan /headmaster
Masalah: `roleTabExists` tidak memuat `piket`/`headmaster` dan kedua handler mengabaikan `{tab}`, jadi `/piket/apa-saja` membalas 200 dengan portal kosong.
Perbaikan: kedua peran masuk peta prefix; handler memvalidasi tab dan memanggil `renderNotFoundUI`.
Verifikasi: `TestRoleTabExistsCoversEveryPortal`, `go vet`, `go test ./...` hijau.

## 2026-12-11 — beranda murid di ponsel
Masalah: di HP foto sampul memakan hampir satu layar, meteran jatuh ke satu kolom panjang, dan ikon kartu validasi mengambang di tengah judul dua baris.
Penyebab: breakpoint ≤560 menumpuk semua blok jadi satu kolom; `.leader-title` memakai `align-items: center`.
Perbaikan: pita foto 180px dengan crop wajah, meteran tetap 2×2, fakta jadi baris label–nilai, aksi pengurus selebar kartu, ikon sejajar baris judul.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...` hijau; 390px & 360px tanpa scroll horizontal.

## 2026-12-10 — kode pass gerbang memakai tanggal server
Masalah: kode pass memakai `time.Now()` (UTC server) sementara log ditampilkan dalam `Asia/Jakarta`, jadi di sekitar tengah malam kode tidak cocok dengan tanggal yang terlihat.
Perbaikan: derivasi memakai `schoolDate()` (tanggal sekolah) sehingga sejalan dengan tampilan log.
Verifikasi: `TestGatePassCodeBindsDateTypeAndSecret`, vet + test hijau.

## 2026-12-11 — SPP tidak di hero beranda murid
Masalah: sisa SPP tampil tiga kali (chip hero, tautan kaki hero, kartu keuangan) sehingga hero yang seharusnya tentang belajar ikut terasa seperti kasir.
Perbaikan: chip SPP dan baris bobot dihapus dari hero; kartu keuangan jadi satu-satunya sumber nominal (judul "Tagihan SPP {periode}", status Lunas); kartu presensi tanpa catatan tidak lagi menampilkan nilai besar kosong.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...` hijau; dashboard siswa ter-render tanpa `portfolio-chip`/`Sisa SPP`.

## 2026-12-11 — peran kelas bukan badge, ikon tanpa latar
Masalah: Ketua Kelas/Sekretaris/Beasiswa tampil sebagai pill badge di badan hero; judul prestasi italic-serif berwarna amber dengan ikon award; ikon CTA dibungkus lingkaran latar.
Perbaikan: peran kelas + beasiswa pindah ke teks biasa abu-abu (#5C6770) di bawah nama, digabung baris dengan julukan prestasi; ikon award, lingkaran CTA, latar kotak inisial dan tombol pojok dihapus; judul prestasi jadi sans biasa.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...` hijau; dashboard siswa ter-render tanpa `portfolio-badges`/`portfolio-cta-dot`, "Ketua Kelas" muncul sebagai `.portfolio-title` di bawah nama.

## 2026-12-15 — landing Texar tidak boleh tampilkan data demo state
Masalah: `renderHomePage` menerbitkan majors/mitra fiksi dari `app_state` (TKJ/AKL, Telkom Akses) dan kepsek dari akun role; publik melihat data bukan Texar.
Perbaikan: handler saring katalog 5 konsentrasi Texar (TKRO/TBO/RPL/TMI/TM), fallback 5 kartu dari `PROFIL-SMKS-TEXAR.md` bila rombel kosong; kepsek+alamat/kontak dari `school_profiles`; `app_state.majors/pklPlacements` di DB dikosongkan.
Verifikasi: `go vet` + `go test` hijau; curl `/` 200: 5 kartu tampil, TKJ/AKL/mitra fiksi hilang, kepsek "Drs. Nurhayat Arif, M.T".

## 2026-12-16 — beranda murid terlalu putih dan padat teks
Masalah: kartu beranda murid hanya latar putih dengan paragraf dan meteran tipis, terasa polos di HP.
Perbaikan: sampul peach diberi pola lingkaran, angka jadi ubin, meteran jadi ubin berikon, kartu keuangan/presensi/kuis berpanel warna lembut, tautan kaki jadi dua kartu pintasan.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...` hijau; Chromium 390/360/1440 tanpa scroll samping.

## 2026-12-16 — prioritas beranda murid dan tombol HP
Masalah: urutan kartu menaruh keuangan di atas aksi harian, dan tombol aksi melebar penuh di HP.
Perbaikan: urutan jadi identitas → Hari Ini (kuis, presensi) → Keuangan → Kelas → Catatan; tombol mengikuti lebar teks.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...` hijau; Chromium 360/390/1440 tanpa scroll samping.

## 2026-12-16 — beranda murid ringkas dan berpola
Masalah: kartu kuis, presensi, validasi kelas, dan catatan wali berdiri sendiri sehingga beranda panjang dan putih polos.
Perbaikan: gabung kuis+presensi jadi kartu "Hari Ini", gabung validasi+catatan jadi "Kelas & Wali", tambah latar titik dan lingkaran lembut.
Verifikasi: `templ generate`, `go vet ./...`, `go test ./...` hijau; Chromium 360/390/1440 tanpa scroll samping.

## 2026-12-16 — kiosk ujian selalu mapel pertama & GPS PKL mati
Masalah: klik "Kerjakan" mapel ke-2 membuka mapel ke-1; check-in PKL tak pernah dapat GPS.
Penyebab: `?subject=` (ID jadwal) tak pernah dibaca builder (selalu READY pertama); `Permissions-Policy: geolocation=()` memblokir GPS origin sendiri.
Perbaikan: `selectActiveExam` honori ID hanya bila READY (WAITING/SUBMITTED jatuh ke READY pertama); header jadi `geolocation=(self)`, kamera/mikrofon tetap `()`.
Verifikasi: `go vet ./...`, `go test ./...` hijau (2 test baru); server restart, `curl -I /login` → `geolocation=(self)`.

## 2026-12-16 — topbar dihapus, isi uniknya pindah ke nav
Masalah: header/topbar portal duplikat nav (bantuan, logout mobile) dan memakan ruang; tapi keamanan akun, logout desktop, reset demo hanya ada di topbar.
Perbaikan: komponen Topbar dihapus dari `layout.Base`; Keamanan Akun, Verifikasi publik, reset demo, logout pindah ke footer sidebar; Keamanan Akun masuk drawer mobile; tombol "Lainnya" kini selalu tampil agar peran bermenu ≤4 (piket/disiplin/kepsek/developer) tetap bisa membuka drawer.
Verifikasi: `templ generate`, `go vet`/`go test` hijau; server restart, `/login` 200, generated sidebar/drawer memuat tautan akun dan base tanpa `topbar`.

## 2026-12-16 — kepala kartu portofolio terasa header di mobile
Masalah: setelah topbar dihapus, baris kepala kartu portofolio Beranda murid (inisial, kelas, NISN, tombol menu) tetap tampil seperti header aplikasi kedua di ponsel; tombol "Lainnya" bottom nav khusus siswa juga disembunyikan CSS lama sehingga pembuka drawer hanya ada di baris itu.
Perbaikan: ≤960px `.portfolio-head` disembunyikan dan aturan penyembunyi `[data-drawer-toggle]` bottom nav dicabut — drawer kini dibuka dari "Lainnya"; desktop tidak berubah (nama lengkap tetap di sampul).
Verifikasi: `templ generate`, `go vet`/`go test` hijau; server restart, CSS terlayani memuat aturan baru (`app.css?v=20261216k`).

## 2026-12-16 — berkas TU dihapus dari halaman siswa, tab menjadi Tugas
Masalah: menu "Berkas & Tugas" siswa memuat unggah dokumen TU yang tidak lagi dipakai, padahal daftar tugas guru dan unggah tugas praktik di halaman yang sama masih berfungsi.
Perbaikan: blok arsip dokumen TU dihapus dari `student_portal.templ`; tab `documents` diganti `tasks` di nav, CTA dashboard, roleguide, dan redirect handler tugas; handler+route `POST /student/document/upload` dihapus. Backend dokumen (verifikasi TU, surat, kwitansi, unduh tugas) tidak disentuh.
Verifikasi: `templ generate`, `go vet`/`go test` hijau; server restart, POST upload lama 404, `/student/tasks` ter-gate login.

## 2026-12-16 — warna portal diselaraskan penuh ke landing
Masalah: portal memakai 86 hex unik + gradasi latar di mana-mana sehingga terasa jauh dari landing yang hanya 14 hex; banyaknya berasal dari duplikat teal/amber hasil blok polish bertumpuk dan cucian (wash) per kartu.
Perbaikan: konversi 185 hex non-token ke 24 token kanonis SFS secara sadar-properti (teks/border/background berbeda target demi kontras, teks gelap-latar tetap terang), normalisasi 38 rgba, lalu cabut semua gradasi dekoratif: portal-accent jadi putih, sampul/tile/finance datar token, meter & bar jadi amber solid, tombol/sidebar/drawer navy/slate solid, orb tier datar (biru kembali navy, glow merah stellar jadi teal). Tersisa hanya scrim foto + hairline. Warna status badge (sukses/warning/danger) dipertahankan sebagai semantik.
Verifikasi: dry-run script (0 unmapped) → terapkan; brace/parens seimbang, baris 8452→8339; `go vet`/`go test` hijau; server restart, CSS tersaji 24 hex unik dan `.button-primary` datar `#1A2B4C`.

## 2026-12-16 — wordmark landing dua baris tanpa subjudul; hero kurang tajam
Masalah: wordmark header satu baris panjang ("SMKS TEXAR KARAWANG" + subjudul "Portal Layanan Sekolah") dan foto hero gedung hanya 1024×768 sehingga tampak lunak selebar layar.
Perbaikan: `SchoolLines()` kini memecah nama jadi dua baris (kata terakhir sendiri: "SMKS Texar" / "Karawang"), dipakai logo header+footer landing; elemen `<small>` subjudul dan 6 aturan CSS-nya dihapus. Slide hero diberi `filter: contrast(1.06) saturate(1.08)` untuk persepsi tajam — sumber asli tetap terbatas 1024–1280px, ketajaman sejati butuh file asli resolusi lebih besar dari sekolah.
Verifikasi: `templ generate`, `go vet`/`go test` hijau; server restart, HTML landing memuat `SMKS Texar<br> Karawang` ×2 dan nol `<small>Portal Layanan Sekolah</small>`; CSS tersaji memuat filter slide.

## 2026-12-16 — lengkungan landing ditajamkan (radius diperkecil)
Masalah: swoosh besar (panel logo 140px, hero/footer 200px) terbaca lunak/meleleh di atas foto, tepi lengkungnya tidak tegas.
Perbaikan: radius diperkecil — panel logo 140→72px plus hairline `var(--sf-rule-soft)` di tepi bawah/kanan agar batas kurva terhadap foto terbaca; hero & footer 200→100px (mobile 150→80px, footer mobile 100→56px). Token radius di `AGENTS.md` diperbarui sesuai permintaan user.
Verifikasi: `templ generate`, `go vet`/`go test` hijau; server restart, CSS tersaji (`?v=20261216n`) memuat radius baru di kelima titik.

## 2026-12-17 — palet warna disesuaikan identitas SMKS Texar

Masalah: palet SFS lama (navy `#1A2B4C`, amber `#FAA21B`, teal `#00AFA9`, slate `#373E43`) belum mencerminkan identitas resmi SMKS Texar Karawang (situs resmi `#003355` + `#FFCC00`, logo biru langit/hijau padi-kapas).
Perbaikan: peta hex+rgba lama ke palet Texar di `app.css`/`landing.css` (navy `#003355`, emas `#FFCC00` + teks `#6B4D00`, biru langit `#107AAB`, slate `#243D4D`, sukses `#1E7A50`); teks di atas emas memakai navy `#003355` (kartu `.sf-color-secondary`, `.role-pill`, `.sf-utility-cta`); `theme-color` + manifest + favicon + versi CSS (`v=20261217a`) diselaraskan lalu `templ generate`.
Verifikasi: `go vet ./...`, `go test ./...` hijau; Playwright 1440/900/390 tanpa luapan horizontal, gambar rusak, atau galat konsol; hover kartu emas teks navy di atas `#FFCC00` (8,66:1).

## 2026-12-17 — latar kanvas diberi tint biru langit Texar

Masalah: kanvas landing masih putih `#fff` dan portal `#f5f8fa` netral sehingga belum terasa sebagai identitas Texar.
Perbaikan: `--sf-paper`/`.sf-body` landing, `--bg`/`--login-pale` portal, `.login-shell-simple`/`.login-body` memakai tint `#EEF5FB` (turunan biru langit logo); panel dalam `#F3F8FC`; `background_color` manifest ikut `#EEF5FB`; versi CSS `v=20261217b`.
Verifikasi: `go vet`/`go test` hijau; Playwright 1440/390 `bodyBg` `rgb(238,245,251)`, seksi alternatif tetap putih, tanpa luapan/galat konsol; kontras teks terendah 4,53:1.



## 2026-12-17 — palet hangat dari bangunan Texar + transisi seksi & footer

Masalah: palet navy/biru langit belum berakar pada gedung Texar; seksi `.sf-section-alt`/`.sf-reach` berlatar putih memotong kanvas, `.sf-lead` menempel kiri di bawah judul tengah, sudut footer `0 100px` mempertemukan dua latar; skip-link landing tampil terakota di atas terakota.
Perbaikan: petakan hex+rgba ke palet hangat (terakota `#8F4A28`, cokelat atap `#3B2D23`/`#4A3729`, hijau gapura `#2F6B5E`, krem fasad `#F6F1E6`, panel `#F0E8DA`, border `#E4D9C8`) di `app.css`/`landing.css`/favicon/manifest/theme-color; teks di atas emas pakai `#3B2D23`; `.sf-section-alt` & `.sf-reach` transparan; `.sf-lead` `margin-inline:auto` + border + radius `0 20px 0 0`; `.sf-body .skip-link` tetap putih; versi CSS `v=20261217c`; `AGENTS.md` §12 diperbarui.
Verifikasi: `go vet ./...`, `go test ./...` hijau; Playwright 1440/390 body krem `#F6F1E6`, footer `#3B2D23`, seksi transparan, tanpa luapan/galat konsol; audit kontras `/` & `/login` bersih (sisa laporan hanya overlay foto `.sf-card-hover` yang tersembunyi).

## 2026-12-17 — kartu "Belajar di SMKS Texar" rata 4 kolom & sejajar

Masalah: `.sf-media-grid` memakai `repeat(auto-fill, minmax(220px, 1fr))` sehingga di layar lebar membentuk 5 trek untuk 4 kartu — kartu menggantung di kiri dengan satu kolom kosong, lebar kartu menyusut ke 242px, dan subjudul "Mushola, perpustakaan, kantin" terlipat dua baris sehingga tinggi isi kartu tidak seragam.
Perbaikan: `.sf-media-grid` jadi `repeat(4, minmax(0, 1fr))` di desktop, turun ke 2 kolom pada `max-width: 991px` (aturan 2 kolom lama di ≤560 tetap); `.sf-media-body` diberi `flex: 1` agar isi mengisi penuh tinggi kartu yang direntangkan grid; versi `landing.css?v=20261217d` di 4 halaman pemakainya.
Verifikasi: `go vet ./...`, `go test ./...` hijau; Playwright 1920/1440 empat kolom 307,5px mengisi penuh grid 1290px dengan tinggi & isi kartu identik (body 71,4px); 1024 tetap 4 kolom 217,5px sejajar; 390 dua kolom rapi tanpa luapan.

## 2026-12-17 — palet hangat dikurangi coklat, digeser sedikit oranye

Masalah: palet hangat hasil pemetaan bangunan terlalu banyak unsur coklat (heading `#4A3729`, footer `#3B2D23`, teks `#5A4A3C`, kanvas krem-kecoklatan `#F6F1E6`) dan terakota `#8F4A28` terbaca kecoklatan, sehingga halaman terasa berat.
Perbaikan: peta hex+rgba ke palet lebih oranye dan netral hangat: primer `#B24D18` (hover `#933F13`, soft `#FCE6D5`), gelap arang `#2B2420`, heading `#33271F`, teks `#261F1B`/`#4E443D`/`#72675E`, kanvas `#FFF6EC`, panel `#F9EEE1`, border `#F0DFCE`/`#DFC9B4`; hijau gapura, emas, sukses, danger tetap; `AGENTS.md` §12, favicon, manifest, theme-color, dan versi CSS (`app.css` `v=20261217d`, `landing.css` `v=20261217e`) diselaraskan.
Verifikasi: `go vet ./...`, `go test ./...` hijau; kontras putih di primer 5,29:1, primer di kanvas 4,95:1, isi 8,86:1, muted 5,15:1, putih di arang 15,26:1, arang di emas 10,09:1; Playwright 1440/390 tanpa luapan/galat konsol; audit kontras `/` & `/login` bersih.


## 2026-12-17 — palet logo Texar + kartu "Belajar di" mengikuti Program keahlian

Masalah: palet sebelumnya berakar pada bangunan (oranye terakota) bukan logo; kartu "Belajar di SMKS Texar Karawang" masih grid media kecil 4 kolom sedangkan "Program keahlian" memakai kartu besar 450px berbingkai `0 76px 0 0` dengan blok warna dan overlay hover.
Perbaikan: petakan hex+rgba oranye/hangat ke palet logo (navy crest `#122247` + hover `#0C1A36`, emas `#ECA83E` + hover `#D9952C`, biru langit `#0F6C99` + hover `#0B567C`, slate `#17324F`, kanvas `#F3F8FC`, panel `#EAF2F9`, border `#D9E5EF`/`#BFD2E2`; teks di atas emas memakai slate gelap) di `app.css`/`landing.css`/favicon/manifest/theme-color; `#magic` di `home.templ` + `home_templ.go` memakai `.sf-cards-3 sf-magic-wide` (kartu `.sf-card` 450px, sudut `0 76px 0 0`, overlay hover, warna primary/secondary/third/fourth) dan `.sf-media-grid sf-magic-compact` ≤560px — isi, judul, foto, dan tautan 4 kartu tidak diubah; aturan `.sf-program-*` digabung dengan `.sf-magic-*`; versi CSS `app.css?v=20261217e`, `landing.css?v=20261217f`; `AGENTS.md` §12 diperbarui.
Verifikasi: `go vet ./...`, `go test ./...` hijau; Playwright 1920/1440/1024/390: `#magic` 4 kartu 300px (1024: 2 kolom 450px; 390: compact 2 kolom setara `#program`), tinggi 450px, radius sama, tanpa luapan/galat konsol; kontras teks utama terendah 4,79:1 (muted di panel), teks di atas emas `#17324F` (6,38:1); `go build` + server 3001 `/api/health` 200.
