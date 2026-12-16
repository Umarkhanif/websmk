# CONTOH DEMO — Ekstrakurikuler & Mitra PKL

> ⚠️ **BUKAN DATA RESMI.** Isi file ini disusun untuk keperluan demo WESMK.
> Nama perusahaan dan sebagian eskul di bawah adalah **karangan/placeholder**.
> Sebelum dipakai sekolah sungguhan, ganti dengan data nyata dari Admin TU / BKK / koordinator PKL.
> Identitas sekolah yang resmi tetap di `docs/PROFIL-SMKS-TEXAR.md`.

## 1. Ekstrakurikuler

Dari situs resmi sekolah (`PROFIL-SMKS-TEXAR.md` §5):

| Eskul | Status |
|---|---|
| OSIS | nyata (situs resmi) |
| Paskibra | nyata (situs resmi) |
| Pramuka | nyata (situs resmi) |
| PMP (Perlindungan Masyarakat / linmas sekolah) | nyata (situs resmi) |
| Olahraga | nyata (situs resmi) |

Tambahan **contoh demo** (belum terverifikasi, jangan diklaim nyata):

| Eskul | Bidang |
|---|---|
| PMR | Kesehatan |
| Rohis / Tahfidz | Keagamaan |
| Futsal | Olahraga |
| Bola Voli | Olahraga |
| Bulu Tangkis | Olahraga |
| Pencak Silat | Bela diri |
| Band / Seni Musik | Seni |
| Tari Tradisional | Seni |
| Fotografi & Media | Kreatif |
| KIR (Karya Ilmiah Remaja) | Akademik |
| English Club | Bahasa |
| IT / Robotika Club | Teknologi (relevan RPL & Mekatronika) |
| E-Sport | Hobi |

## 2. Mitra industri PKL

**Semua nama PT/CV di bawah adalah karangan untuk demo.** Jangan tampilkan sebagai
mitra nyata; struktur kolomnya yang dipakai, namanya diganti nanti.

| Konsentrasi keahlian | Contoh mitra (placeholder) |
|---|---|
| TKRO — Teknik Kendaraan Ringan Otomotif | PT Sinar Motor Karawang (contoh); CV Jaya Bengkel Mandiri (contoh) |
| TBO — Teknik Bodi Otomotif | CV Cat Oto Mandiri (contoh); PT Bodi Karya Karawang (contoh) |
| RPL — Rekayasa Perangkat Lunak | PT Digi Kreasi Nusantara (contoh); CV Logika Soft Cikampek (contoh) |
| TMI — Teknik Mekanik Industri | PT Manufaktur Sejahtera Karawang (contoh); CV Teknik Presisi Mandiri (contoh) |
| TM — Mekatronika | PT Elektro Otomasi Nusantara (contoh); CV Robotika Prima (contoh) |

## 3. Cara pasang di demo

Data ini sudah dipasang ke database demo lewat `scripts/demo/texar-demo-state.sql`
(merge ke `app_state`, idempotent, tidak menimpa `pklPlacements` yang sudah berisi):

```bash
psql "$DATABASE_URL" -f scripts/demo/texar-demo-state.sql
```

Landing membaca kunci `extracurriculars` dan `pklPlacements` dari `app_state`
(`renderHomePage`), jadi tidak perlu restart server setelah SQL dijalankan.

## 4. Aturan pakai

1. Selalu tampilkan label "contoh/demo" di UI selama data ini dipakai.
2. Ganti nama lewat master data / Admin TU, bukan edit kode.
3. Landing WESMK membaca mitra dari data PKL (`PROFIL-SMKS-TEXAR.md` §7) — jangan hardcode nama perusahaan di templ.
