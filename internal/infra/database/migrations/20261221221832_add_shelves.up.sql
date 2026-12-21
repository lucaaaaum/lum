-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_user_settings" table
CREATE TABLE `new_user_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `default_document_visibility` text NOT NULL DEFAULT ('private'), `default_document_downloadable` bool NOT NULL DEFAULT (true), `profile_visibility` text NOT NULL DEFAULT ('private'), `default_reading_visibility` text NOT NULL DEFAULT ('private'), `default_shelf_visibility` text NOT NULL DEFAULT ('private'), `resume_abandoned_readings` bool NOT NULL DEFAULT (true), `reader_fetch_ahead` integer NULL, `reader_fetch_behind` integer NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_settings_users_settings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- copy rows from old table "user_settings" to new temporary table "new_user_settings"
INSERT INTO `new_user_settings` (`id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `default_reading_visibility`, `resume_abandoned_readings`, `reader_fetch_ahead`, `reader_fetch_behind`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `default_reading_visibility`, `resume_abandoned_readings`, `reader_fetch_ahead`, `reader_fetch_behind`, `user_id` FROM `user_settings`;
-- drop "user_settings" table after copying rows
DROP TABLE `user_settings`;
-- rename temporary table "new_user_settings" to "user_settings"
ALTER TABLE `new_user_settings` RENAME TO `user_settings`;
-- create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- create "shelves" table
CREATE TABLE `shelves` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `name` text NOT NULL, `description` text NULL, `visibility` text NOT NULL DEFAULT ('private'), `owner_id` uuid NULL, PRIMARY KEY (`id`), CONSTRAINT `shelves_users_shelves` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE CASCADE, CONSTRAINT `shelf_instance_public` CHECK (owner_id IS NOT NULL OR visibility = 'public'));
-- create index "shelf_owner_id_name" to table: "shelves"
CREATE INDEX `shelf_owner_id_name` ON `shelves` (`owner_id`, `name`);
-- create "shelf_entries" table
CREATE TABLE `shelf_entries` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `document_id` uuid NOT NULL, `shelf_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `shelf_entries_documents_shelf_entries` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE, CONSTRAINT `shelf_entries_shelves_entries` FOREIGN KEY (`shelf_id`) REFERENCES `shelves` (`id`) ON DELETE CASCADE);
-- create index "shelfentry_shelf_id_document_id" to table: "shelf_entries"
CREATE UNIQUE INDEX `shelfentry_shelf_id_document_id` ON `shelf_entries` (`shelf_id`, `document_id`);
-- create index "shelfentry_document_id" to table: "shelf_entries"
CREATE INDEX `shelfentry_document_id` ON `shelf_entries` (`document_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
