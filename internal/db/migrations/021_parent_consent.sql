-- Parent consent is recorded at onboarding: which policy version was accepted
-- and when. Empty version means the account predates recorded consent.
ALTER TABLE parent_profiles ADD COLUMN IF NOT EXISTS consent_version TEXT NOT NULL DEFAULT '';
ALTER TABLE parent_profiles ADD COLUMN IF NOT EXISTS consent_at TIMESTAMPTZ;
