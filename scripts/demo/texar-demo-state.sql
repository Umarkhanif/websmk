-- CONTOH DEMO: memasang daftar ekstrakurikuler + mitra PKL contoh ke app_state.
--
-- ⚠️ BUKAN DATA RESMI (lihat docs/DEMO-ESKUL-MITRA-PKL.md).
-- Nama perusahaan di bawah adalah karangan; ganti dengan data nyata dari
-- Admin TU / BKK / koordinator PKL sebelum dipakai sekolah sungguhan.
--
-- Idempotent & aman diulang:
--   * `extracurriculars` selalu diganti dengan daftar contoh ini.
--   * `pklPlacements` HANYA diisi bila masih kosong, supaya data PKL nyata
--     (kalau suatu saat ada) tidak pernah tertimpa.
--
-- Pakai:
--   psql "$DATABASE_URL" -f scripts/demo/texar-demo-state.sql

INSERT INTO app_state (id, data) VALUES (1, '{}'::jsonb)
ON CONFLICT (id) DO NOTHING;

UPDATE app_state SET
    data = jsonb_set(
        jsonb_set(
            data,
            '{extracurriculars}',
            $eskul$[
                {"name": "OSIS",                 "field": "Organisasi siswa"},
                {"name": "Pramuka",              "field": "Kepanduan"},
                {"name": "Paskibra",             "field": "Kedisiplinan"},
                {"name": "PMP",                  "field": "Perlindungan masyarakat"},
                {"name": "PMR",                  "field": "Kesehatan"},
                {"name": "Rohis",                "field": "Keagamaan"},
                {"name": "Olahraga",             "field": "Olahraga umum"},
                {"name": "Futsal",               "field": "Olahraga"},
                {"name": "Bola Voli",            "field": "Olahraga"},
                {"name": "Bulu Tangkis",          "field": "Olahraga"},
                {"name": "Pencak Silat",         "field": "Bela diri"},
                {"name": "Band",                 "field": "Seni musik"},
                {"name": "Tari Tradisional",     "field": "Seni"},
                {"name": "Fotografi & Media",    "field": "Kreatif"},
                {"name": "IT / Robotika Club",   "field": "Teknologi"},
                {"name": "English Club",         "field": "Bahasa"}
            ]$eskul$::jsonb,
            true
        ),
        '{pklPlacements}',
        CASE
            WHEN coalesce(jsonb_array_length(data->'pklPlacements'), 0) = 0
            THEN $mitra$[
                {"companyName": "PT Sinar Motor Karawang",        "industrySector": "Otomotif"},
                {"companyName": "CV Jaya Bengkel Mandiri",        "industrySector": "Otomotif"},
                {"companyName": "CV Cat Oto Mandiri",             "industrySector": "Bodi Otomotif"},
                {"companyName": "PT Bodi Karya Karawang",         "industrySector": "Bodi Otomotif"},
                {"companyName": "PT Digi Kreasi Nusantara",       "industrySector": "Jasa IT"},
                {"companyName": "CV Logika Soft Cikampek",        "industrySector": "Software"},
                {"companyName": "PT Manufaktur Sejahtera Karawang", "industrySector": "Manufaktur"},
                {"companyName": "CV Teknik Presisi Mandiri",      "industrySector": "Manufaktur"},
                {"companyName": "PT Elektro Otomasi Nusantara",   "industrySector": "Otomasi Industri"},
                {"companyName": "CV Robotika Prima",              "industrySector": "Elektronika"}
            ]$mitra$::jsonb
            ELSE data->'pklPlacements'
        END,
        true
    ),
    updated_at = now()
WHERE id = 1;
