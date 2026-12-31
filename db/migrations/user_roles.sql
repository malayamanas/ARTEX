-- depends-on: 0029_users
ALTER TABLE users ADD COLUMN IF NOT EXISTS role text NOT NULL DEFAULT 'operator'
    CONSTRAINT users_role_valid CHECK (role IN ('administrator', 'operator', 'viewer'));
UPDATE users SET role = 'administrator' WHERE is_break_glass;
