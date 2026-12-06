-- One school profile row. Letters refuse to be issued until the letterhead and
-- headmaster are filled, so no fictional signer can leak into real documents.
CREATE TABLE IF NOT EXISTS school_profiles (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    name TEXT NOT NULL DEFAULT '',
    npsn TEXT NOT NULL DEFAULT '',
    letter_code TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    website TEXT NOT NULL DEFAULT '',
    headmaster_name TEXT NOT NULL DEFAULT '',
    headmaster_nip TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO school_profiles (id) VALUES (1) ON CONFLICT (id) DO NOTHING;
