-- SMKS TEXAR Karawang is the one school this deployment serves (see
-- docs/PROFIL-SMKS-TEXAR.md). Fill the letterhead only while the profile is
-- still blank: a profile an Admin TU already edited must never be overwritten
-- by a migration. Headmaster NIP stays empty (not published by the school).
UPDATE school_profiles
SET name = 'SMKS TEXAR KARAWANG',
    npsn = '20267937',
    letter_code = 'SMK TEXAR',
    address = 'Jl. Raya Kosambi RT.06 RW.19, Ds. Duren, Kec. Klari',
    city = 'Karawang',
    phone = '0267 8617 614',
    email = 'smktexarkarawang@gmail.com',
    website = 'https://www.smktexarkarawang.com',
    headmaster_name = 'Drs. Nurhayat Arif, M.T',
    updated_at = now()
WHERE id = 1
  AND TRIM(name) = ''
  AND TRIM(headmaster_name) = '';
