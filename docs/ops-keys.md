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

## Pemeriksaan sebelum deploy

```bash
WESMK_ENV=production go run ./cmd/wesmk
```

Start harus gagal dengan pesan jelas bila salah satu kunci kurang panjang.
