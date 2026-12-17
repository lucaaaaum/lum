-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_documents" table
CREATE TABLE `new_documents` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `description` text NULL, `original_filename` text NULL, `visibility` text NOT NULL DEFAULT ('private'), `downloadable` bool NOT NULL DEFAULT (true), `file_id` uuid NOT NULL, `manifestation_id` uuid NULL, `owner_id` uuid NULL, PRIMARY KEY (`id`), CONSTRAINT `documents_files_documents` FOREIGN KEY (`file_id`) REFERENCES `files` (`id`) ON DELETE RESTRICT, CONSTRAINT `documents_manifestations_documents` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE SET NULL, CONSTRAINT `documents_users_documents` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE SET NULL);
-- copy rows from old table "documents" to new temporary table "new_documents"
INSERT INTO `new_documents` (`id`, `created_at`, `updated_at`, `description`, `original_filename`, `visibility`, `file_id`, `manifestation_id`, `owner_id`) SELECT `id`, `created_at`, `updated_at`, `description`, `original_filename`, `visibility`, `file_id`, `manifestation_id`, `owner_id` FROM `documents`;
-- drop "documents" table after copying rows
DROP TABLE `documents`;
-- rename temporary table "new_documents" to "documents"
ALTER TABLE `new_documents` RENAME TO `documents`;
-- create "new_user_settings" table
CREATE TABLE `new_user_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `default_document_visibility` text NOT NULL DEFAULT ('private'), `default_document_downloadable` bool NOT NULL DEFAULT (true), `profile_visibility` text NOT NULL DEFAULT ('private'), `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_settings_users_settings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- copy rows from old table "user_settings" to new temporary table "new_user_settings"
INSERT INTO `new_user_settings` (`id`, `created_at`, `updated_at`, `default_document_visibility`, `profile_visibility`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `default_document_visibility`, `profile_visibility`, `user_id` FROM `user_settings`;
-- drop "user_settings" table after copying rows
DROP TABLE `user_settings`;
-- rename temporary table "new_user_settings" to "user_settings"
ALTER TABLE `new_user_settings` RENAME TO `user_settings`;
-- create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
