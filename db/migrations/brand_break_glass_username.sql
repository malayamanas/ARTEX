-- depends-on: 0029_users
-- Rename the break-glass account that 0029_users seeds ('ARTEX') to the product
-- brand, so the backend's break-glass username constant matches the seeded row
-- on every install, fresh or upgraded. Idempotent: once renamed, the WHERE no
-- longer matches. Skipped when a row with the new name already exists, so it can
-- never collide with the case-insensitive unique username index.
UPDATE users
   SET username = 'PurpleSpider',
       display_name = CASE WHEN display_name IN ('ARTEX', '') THEN 'PurpleSpider' ELSE display_name END
 WHERE lower(username) = 'artex'
   AND is_break_glass
   AND NOT EXISTS (SELECT 1 FROM users u2 WHERE lower(u2.username) = 'purplespider');
