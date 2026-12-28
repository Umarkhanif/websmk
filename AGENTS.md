# Aturan Kerja Repository — WESMK (WAJIB DIBACA AI)

Project: **WESMK** — ERP SMK (Go + templ/HTMX + PostgreSQL 16 + Redis 7). Deployment ini khusus satu sekolah: **SMKS TEXAR Karawang** — identitas resmi (NPSN, visi-misi, konsentrasi keahlian) di `docs/PROFIL-SMKS-TEXAR.md`; jangan pakai nama/jurusan sekolah fiksi lama untuk data nyata.
Stack terkunci: Go 1.26+, Go templ, HTMX 2.x, Alpine.js, pgx/v5, sqlc-style manual. CSS ditulis tangan di `internal/ui/assets/` (app.css, landing.css) — **tidak ada Tailwind/PostCSS/build step**. **React/Vite sudah dihapus; jangan reintroduce.**

Urutan baca untuk agent baru: `AGENTS.md` (satu-satunya aturan kerja + style visual) → `docs/PETA-PROYEK.md` (apa proyek ini, status, arsitektur).

## 1. Snapshot sebelum edit massal
Sebelum mengubah >5 file atau menjalankan script apa pun:
```bash
git add -A && git commit -m "snapshot: sebelum <apa yang akan diubah>"
```
Belum ada git repo? Inisialisasi dulu: `git init && git add -A && git commit -m "baseline"`.

## 2. Commit di akhir setiap task
Commit hanya file yang disentuh via pathspec:
```bash
git add <file1> <file2> && git commit -m "<deskripsi>" -- <file1> <file2>
```
Dilarang `git add -A` / `git commit` polos di repo multi-sesi.

## 3. Dilarang perintah destruktif tanpa izin
Tidak pernah: `git reset --hard`, `git checkout --`, `git restore`, `git clean`, `rm -rf` pada folder project, branch switch yang membuang perubahan.

## 4. Dilarang menghapus .bak/.orig/.rej
File cadangan = bukti konten hilang.

## 5. Batch rewrite hanya dry-run + verifikasi
- Dry-run dulu, tampilkan hitungan file.
- Setelah tulis, verifikasi: `go vet ./...` + `go test ./...` harus hijau.
- Jika jumlah baris Go turun drastis (>10%), red flag — kembalikan.

## 6. Gaya kode: LAZY / ponytail (WAJIB)
- YAGNI: jangan buat file/class/helper/config/flag tanpa permintaan.
- Perbaiki 1 file, jangan refactor 200.
- No helper untuk 1 call site.
- Pakai yang sudah ada dulu (internal/*, Go stdlib).
- Tanpa dependency baru untuk hal yang bisa 5 baris.
- No batch script untuk masalah sekali pakai.
- Kalau ragu: jangan tulis, tanya user.

## 7. Aturan data & keamanan (WESMK)
- Uang, PIN, OTP, HMAC, kunci jawaban, rubrik **wajib server-side**.
- `financial_audit_ledgers` append-only (trigger sudah ada) — jangan UPDATE/DELETE.
- Jangan simpan data sensitif di browser/state client.
- Login-bypass demo `WESMK_DEMO_NOAUTH` masih ada khusus dev: semua request memakai user `usr-demo` dan login mati; kode memaksa `false` saat `WESMK_ENV=production`. Akun nyata lewat `WESMK_USERS` (bootstrap minimal satu `admin_tu`).
- Jangan commit secret/API key.

## 8. Database & migrasi
- Semua perubahan schema via `internal/db/migrations/NNN_*.sql`.
- Migrasi harus idempotent (`CREATE TABLE IF NOT EXISTS`).
- Jangan edit migrasi yang sudah applied; buat migrasi baru.
- Jalankan `go test ./...` setelah migrasi.

## 9. Verifikasi mutlak
Sebelum selesai task:
```bash
go vet ./... && go test ./...
```
Server harus boot: `PORT=3001 go run ./cmd/wesmk`.

## 10. Struktur penting
```
cmd/wesmk/        entrypoint
internal/auth/    Argon2id, sesi, magic link, rate limit
internal/httpapi/ router, middleware, handler, UI templ
internal/store/   Postgres + Redis
internal/db/      pool + migrasi SQL embedded
internal/state/   scoping baca/merge tulis per peran
internal/ui/      templ + HTMX + assets
```

## 11. Catat pelajaran
Setelah fix bug, tambahkan 1 entri singkat di `docs/pelajaran/<area>.md` (jika ada) dalam commit yang sama. Maksimal 5 baris per entri, hanya bug nyata.

## 12. Style visual (wajib, "SFS skin" + palet logo SMKS Texar)

Referensi tata letak: **https://sfschool.org/About-Us**. Palet diambil dari logo SMKS Texar Karawang: crest navy + emas, emblem biru langit/hijau padi-kapas/emas/pita merah. Porsi dijaga — kanvas terang dominan, navy untuk struktur & aksi, emas hanya aksen, biru langit penunjang, hijau & merah untuk status. Semua UI baru (landing & portal) harus konsisten dengan token dan komponen yang sudah ada. Jangan ganti palet/font/radius tanpa persetujuan user.

### Token wajib (lihat `internal/ui/assets/app.css` `:root` & `landing.css` `.sf-body`)

- Primary/navy crest logo: `#122247` (hover `#0C1A36`, soft `#E3ECF7`); merah hanya untuk error/danger
- Gelap navy (footer, utility bar, sidebar): `#122247`; heading/judul: `#17324F`
- Secondary/emas crest logo: `#ECA83E` (hover `#D9952C`, soft `#FDF2DF`, text `#6B4708`); teks di atas emas wajib navy `#122247`
- Third/biru langit emblem: `#0F6C99` (hover `#0B567C`)
- Teks: `#102238` (ink), isi `#3F566C`, muted `#546D80`
- Surface: `#FFFFFF`, kanvas kertas langit `#F3F8FC`, panel dalam `#EAF2F9`, border `#D9E5EF` (kuat `#BFD2E2`)
- Sukses (hijau padi-kapas): `#1E7A50` / `#E7F4EC`; danger tetap `#B3261E` / `#FBEDEA`
- Font sans: `"Poppins"` (heading weight 800/900)
- Font serif: `"PT Serif"` (quote/intro)
- Radius: satu-sisi membulat (`0 76px 0 0`, `0 100px 0 0`, `0 12px 0 0` — swoosh 200px lama ditajamkan ke 100px atas permintaan user 2026-12-16); tombol utama pill (`100px`); panel `6px`/`4px`

### Header landing (WAJIB mirip referensi)

Header `/` meniru `header-style-1` sfschool.org — anatomi yang harus dipertahankan:

1. **Utility bar** tipis di paling atas: latar `#122247`, tinggi ±40px, tautan putih 14px rata kanan (`.sf-header-utility`, `.sf-utility-nav`).
2. **Baris utama** putih tinggi 100px dengan `box-shadow: 0 3px 6px rgba(0,0,0,.16)` dan bayangan lebih tebal saat `.is-scrolled` (`.sf-header-main`).
3. **Logo di kiri**: lambang + wordmark dua baris (nama sekolah terpecah — kota di baris bawah, tanpa subjudul "Portal Layanan Sekolah"; perubahan disetujui user 2026-12-16).
4. **Nav di kanan**: tautan uppercase 0.82rem setinggi baris (`align-self: stretch`), garis hover/aktif 5px warna `--sf-primary` di tepi bawah.
5. **Dropdown** (`<details class="sf-drop">`) = blok warna solid `--sf-primary` dengan tautan putih; bukan panel putih berbingkai.
6. **Aksi kanan**: tombol utama pill (`--sf-primary`) + burger `.sf-menu` di mobile.
7. Di ≤900px utility bar disembunyikan, nav diganti burger, baris mengecil ke 68px.

Jangan mengubah urutan anatomi ini tanpa persetujuan user.

### Aturan style

1. Pakai kelas `.sf-*` yang sudah ada; jangan buat komponen baru tanpa alasan.
2. Jangan ganti warna primary/secondary/third atau font.
3. Radius "satu sisi" untuk kartu/panel/hero/footer; pill untuk tombol utama.
4. Responsif: breakpoint 1080 / 900 / 560 (lihat media query di landing.css).
5. Aksesibilitas: `focus-visible` outline `#0F6C99`, skip-link, semantic HTML.
6. Aset gambar dari `internal/ui/assets/images`; embed pola `images/*.jpg` & `*.png`.
7. Jangan reintroduce React/Vite/Tailwind custom; stack terkunci templ/HTMX/Alpine.
8. Jangan tambah dependency frontend baru.
9. Latar seksi penuh tetap kanvas kertas langit (`.sf-section-alt`, `.sf-reach` transparan); putih hanya untuk kartu/panel agar tidak muncul pita putih mendadak.

Referensi cepat: tata letak https://sfschool.org/About-Us; token portal `internal/ui/assets/app.css` (blok "SFS skin (2026)"); token landing `internal/ui/assets/landing.css` (`.sf-body`); template `internal/ui/pages/home.templ`.
