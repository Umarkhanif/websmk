-- whatsapp_handshake_contacts existed without handlers. Give it the fields the
-- consent flow needs: owner, policy version, opt-out, and a hashed handshake PIN.
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS user_id TEXT REFERENCES users(id) ON DELETE CASCADE;
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS consent_version TEXT NOT NULL DEFAULT '';
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS opted_out BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS verified_at TIMESTAMPTZ;
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS opt_out_at TIMESTAMPTZ;
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS pin_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS pin_expires_at TIMESTAMPTZ;
ALTER TABLE whatsapp_handshake_contacts ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE UNIQUE INDEX IF NOT EXISTS whatsapp_handshake_contacts_user_key
    ON whatsapp_handshake_contacts (user_id) WHERE user_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS whatsapp_handshake_contacts_phone_key
    ON whatsapp_handshake_contacts (phone_wa) WHERE phone_wa <> '';

-- Status of each outgoing message, including messages skipped by consent.
ALTER TABLE notification_queues ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE notification_queues ADD COLUMN IF NOT EXISTS error TEXT NOT NULL DEFAULT '';
