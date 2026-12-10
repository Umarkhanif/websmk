-- A student record can exist before its login account does: demo/imported
-- students arrive from the state blob without a users row, and onboarding
-- creates the account afterwards. The foreign key still applies when set.
ALTER TABLE students ALTER COLUMN user_id DROP NOT NULL;
