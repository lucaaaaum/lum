-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_documents" table
CREATE TABLE `new_documents` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `description` text NULL, `original_filename` text NULL, `visibility` text NOT NULL DEFAULT ('private'), `file_id` uuid NOT NULL, `manifestation_id` uuid NULL, `owner_id` uuid NULL, PRIMARY KEY (`id`), CONSTRAINT `documents_files_documents` FOREIGN KEY (`file_id`) REFERENCES `files` (`id`) ON DELETE RESTRICT, CONSTRAINT `documents_manifestations_documents` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE SET NULL, CONSTRAINT `documents_users_documents` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE SET NULL);
-- copy rows from old table "documents" to new temporary table "new_documents"
INSERT INTO `new_documents` (`id`, `created_at`, `updated_at`, `description`, `original_filename`, `file_id`, `manifestation_id`, `owner_id`) SELECT `id`, `created_at`, `updated_at`, `description`, `original_filename`, `file_id`, `manifestation_id`, `owner_id` FROM `documents`;
-- drop "documents" table after copying rows
DROP TABLE `documents`;
-- rename temporary table "new_documents" to "documents"
ALTER TABLE `new_documents` RENAME TO `documents`;
-- create "new_users" table
CREATE TABLE `new_users` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `username` text NOT NULL, `name` text NULL, `bio` text NULL, `role` text NOT NULL DEFAULT ('member'), PRIMARY KEY (`id`));
-- copy rows from old table "users" to new temporary table "new_users"
INSERT INTO `new_users` (`id`, `created_at`, `updated_at`, `username`, `name`, `bio`) SELECT `id`, `created_at`, `updated_at`, `username`, `name`, `bio` FROM `users`;
-- drop "users" table after copying rows
DROP TABLE `users`;
-- rename temporary table "new_users" to "users"
ALTER TABLE `new_users` RENAME TO `users`;
-- create index "users_username_key" to table: "users"
CREATE UNIQUE INDEX `users_username_key` ON `users` (`username`);
-- create "user_settings" table
CREATE TABLE `user_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `default_document_visibility` text NOT NULL DEFAULT ('private'), `profile_visibility` text NOT NULL DEFAULT ('private'), `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_settings_users_settings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- the oldest account of an instance that already has users becomes its administrator
UPDATE `users` SET `role` = 'admin' WHERE `id` = (SELECT `id` FROM `users` ORDER BY `created_at`, `id` LIMIT 1);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
