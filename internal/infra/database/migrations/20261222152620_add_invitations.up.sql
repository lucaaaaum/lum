-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_users" table
CREATE TABLE `new_users` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `username` text NOT NULL, `name` text NULL, `bio` text NULL, `role` text NOT NULL DEFAULT ('member'), `invitation_id` uuid NULL, PRIMARY KEY (`id`), CONSTRAINT `users_invitations_users` FOREIGN KEY (`invitation_id`) REFERENCES `invitations` (`id`) ON DELETE SET NULL);
-- copy rows from old table "users" to new temporary table "new_users"
INSERT INTO `new_users` (`id`, `created_at`, `updated_at`, `username`, `name`, `bio`, `role`) SELECT `id`, `created_at`, `updated_at`, `username`, `name`, `bio`, `role` FROM `users`;
-- drop "users" table after copying rows
DROP TABLE `users`;
-- rename temporary table "new_users" to "users"
ALTER TABLE `new_users` RENAME TO `users`;
-- create index "users_username_key" to table: "users"
CREATE UNIQUE INDEX `users_username_key` ON `users` (`username`);
-- create index "user_invitation_id" to table: "users"
CREATE INDEX `user_invitation_id` ON `users` (`invitation_id`);
-- create "invitations" table
CREATE TABLE `invitations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `token_hash` text NOT NULL, `label` text NULL, `expires_at` datetime NULL, `max_uses` integer NULL, `use_count` integer NOT NULL DEFAULT (0), `revoked_at` datetime NULL, `creator_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `invitations_users_invitations` FOREIGN KEY (`creator_id`) REFERENCES `users` (`id`) ON DELETE CASCADE, CONSTRAINT `invitation_within_max_uses` CHECK (max_uses IS NULL OR use_count <= max_uses));
-- create index "invitations_token_hash_key" to table: "invitations"
CREATE UNIQUE INDEX `invitations_token_hash_key` ON `invitations` (`token_hash`);
-- create index "invitation_creator_id" to table: "invitations"
CREATE INDEX `invitation_creator_id` ON `invitations` (`creator_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
