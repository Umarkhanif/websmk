# Operasi Kunci Rahasia

WESMK menolak start di `WESMK_ENV=production` bila kunci tidak memenuhi syarat.
Tidak ada fallback ke kunci lain di produksi.

## Kunci wajib

| Env | Minimal | Dipakai untuk |
|---|---|---|
| `WESMK_RECEIPT_SECRET` | 16 karakter | Tanda tangan ledger, kuasa DUDI, surat |
| `WESMK_MFA_KEY` | 32 karakter | Enkripsi secret TOTP saat disimpan |
| `WESMK_CASE_KEY` | 32 karakter | Enkripsi identitas pelapor kasus (disiapkan) |
| `WESMK_TREASURER_PIN` | 6 digit, bukan `123456` | Otorisasi kas Bendahara |

Buat nilai acak, contoh:

```bash
openssl rand -base64 48
```

Simpan di secret manager, bukan di repo atau `.env` yang di-commit.
Mengganti `WESMK_MFA_KEY` tanpa jendela rotasi membuat secret TOTP lama tidak
bisa dibaca.

## Rotasi `WESMK_MFA_KEY` (dua kunci)

1. Buat kunci baru. Set `WESMK_MFA_KEY` = kunci baru dan
   `WESMK_MFA_KEY_PREVIOUS` = kunci lama, lalu restart.
2. Saat startup, WESMK mendekripsi dengan kunci baru; bila gagal, mencoba kunci
   lama, lalu mengenkripsi ulang seluruh secret TOTP dengan kunci baru
   (`EncryptLegacyTOTPSecrets`). Semua penulisan baru memakai kunci baru.
3. Setelah log menunjukkan re-enkripsi selesai dan login MFA diuji, hapus
   `WESMK_MFA_KEY_PREVIOUS` dan restart sekali lagi.

Jendela dua kunci hanya untuk membaca data lama, bukan menulis dengan kunci
lama. Setelah `WESMK_MFA_KEY_PREVIOUS` dihapus, ciphertext lama gagal dibuka
(fail-closed) — pastikan re-enkripsi sudah selesai.

## Object storage dokumen

Dokumen TU dapat disimpan di S3-compatible (AWS S3, Cloudflare R2, MinIO):

```bash
WESMK_S3_ENDPOINT=https://<account>.r2.cloudflarestorage.com
WESMK_S3_BUCKET=wesmk-docs
WESMK_S3_REGION=auto          # "auto" untuk R2, region AWS untuk S3
WESMK_S3_ACCESS_KEY=...
WESMK_S3_SECRET_KEY=...
```

Bila endpoint diisi, kredensial lain wajib lengkap. Upload baru langsung ke
object storage; saat startup blob lama di tabel `document_blobs` disalin ke
bucket (`documents/<id>`), lalu baris ditandai `backend='s3'`. Salinan BYTEA lama
tetap disimpan sebagai cadangan — jangan hapus kolom `data` sebelum rollout stabil
dan backup diverifikasi.

## Provider virtual account

`WESMK_PAYMENT_PROVIDER` memilih gateway VA. Nilai `fake` (default saat
development) menerbitkan nomor sandbox deterministik dari `invoiceId` + nominal
dan tidak pernah memindahkan uang. Produksi menolak `fake`/kosong saat boot;
pasang adapter provider nyata di `internal/payments` lalu daftarkan namanya di
`payments.ForName` sebelum mengisi nilai ini.

## Kiosk ujian (Safe Exam Browser)

Set `WESMK_EXAM_SEB_REQUIRED=true` dan `WESMK_EXAM_SEB_CONFIG_KEY=<64 hex>` untuk
menolak halaman kiosk dan endpoint ujian dari browser biasa. Ambil Config Key
dari SEB Config Tool setelah opsi "Use Browser & Config Keys (send in HTTP
header)" aktif. `APP_URL` harus sama dengan origin yang dipakai siswa (mis.
`https://sekolah.example`) karena SEB menandatangani URL lengkap + Config Key.

- Laptop Windows: Safe Exam Browser, Start URL `/student/exam-kiosk`.
- HP Android: Fully Exam Kiosk (mendukung protokol SEB).
- Bila `WESMK_EXAM_SEB_REQUIRED=true` tetapi Config Key kosong/bukan 64 hex,
  server menolak start.

## Pemeriksaan sebelum deploy

```bash
WESMK_ENV=production go run ./cmd/wesmk
```

Start harus gagal dengan pesan jelas bila salah satu kunci kurang panjang.
