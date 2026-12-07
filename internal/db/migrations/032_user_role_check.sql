-- Enforce valid user roles at the database layer.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'users_role_check'
          AND conrelid = 'users'::regclass
    ) THEN
        ALTER TABLE users
            ADD CONSTRAINT users_role_check
            CHECK (role IN ('student', 'parent', 'treasurer', 'teacher', 'discipline', 'piket', 'admin_tu', 'headmaster', 'developer'));
    END IF;
END $$;
