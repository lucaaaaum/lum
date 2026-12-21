-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_user_settings" table
CREATE TABLE `new_user_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `default_document_visibility` text NOT NULL DEFAULT ('private'), `default_document_downloadable` bool NOT NULL DEFAULT (true), `profile_visibility` text NOT NULL DEFAULT ('private'), `default_reading_visibility` text NOT NULL DEFAULT ('private'), `resume_abandoned_readings` bool NOT NULL DEFAULT (true), `reader_fetch_ahead` integer NULL, `reader_fetch_behind` integer NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_settings_users_settings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- copy rows from old table "user_settings" to new temporary table "new_user_settings"
INSERT INTO `new_user_settings` (`id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `reader_fetch_ahead`, `reader_fetch_behind`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `reader_fetch_ahead`, `reader_fetch_behind`, `user_id` FROM `user_settings`;
-- drop "user_settings" table after copying rows
DROP TABLE `user_settings`;
-- rename temporary table "new_user_settings" to "user_settings"
ALTER TABLE `new_user_settings` RENAME TO `user_settings`;
-- create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- add column "reading_visibility" to table: "system_settings"
ALTER TABLE `system_settings` ADD COLUMN `reading_visibility` text NULL;
-- create "readings" table
CREATE TABLE `readings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `status` text NULL, `rating` integer NULL, `visibility` text NOT NULL DEFAULT ('private'), `unit_id` text NULL, `cfi` text NULL, `text` text NULL, `progression` real NULL, `total_progression` real NULL, `last_read_at` datetime NULL, `document_id` uuid NOT NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `readings_documents_readings` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE, CONSTRAINT `readings_users_readings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- create index "reading_user_id_document_id" to table: "readings"
CREATE UNIQUE INDEX `reading_user_id_document_id` ON `readings` (`user_id`, `document_id`);
-- create index "reading_document_id" to table: "readings"
CREATE INDEX `reading_document_id` ON `readings` (`document_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
