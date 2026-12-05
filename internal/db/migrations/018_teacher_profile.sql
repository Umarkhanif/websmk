-- One teacher profile per login account. Upserts in teacher_admin.go rely on
-- this constraint; without it a retry could duplicate the profile row.
CREATE UNIQUE INDEX IF NOT EXISTS teachers_user_id_key ON teachers (user_id);
