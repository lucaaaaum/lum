-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- add column "pages" to table: "files"
ALTER TABLE `files` ADD COLUMN `pages` integer NULL;
-- create "new_user_settings" table
CREATE TABLE `new_user_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `default_document_visibility` text NOT NULL DEFAULT ('private'), `default_document_downloadable` bool NOT NULL DEFAULT (true), `default_document_others_may_identify` bool NOT NULL DEFAULT (false), `profile_visibility` text NOT NULL DEFAULT ('private'), `default_reading_visibility` text NOT NULL DEFAULT ('private'), `default_annotation_visibility` text NOT NULL DEFAULT ('private'), `default_shelf_visibility` text NOT NULL DEFAULT ('private'), `resume_abandoned_readings` bool NOT NULL DEFAULT (true), `new_collections_of_book` bool NOT NULL DEFAULT (false), `reader_fetch_ahead` integer NULL, `reader_fetch_behind` integer NULL, `single_key_shortcuts` bool NOT NULL DEFAULT (true), `shortcut_keys` json NULL, `motion` text NOT NULL DEFAULT ('system'), `theme` text NOT NULL DEFAULT ('paper'), `color_scheme` text NOT NULL DEFAULT ('system'), `book_view` text NOT NULL DEFAULT ('front'), `interface_language` text NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_settings_users_settings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- copy rows from old table "user_settings" to new temporary table "new_user_settings"
INSERT INTO `new_user_settings` (`id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `default_document_others_may_identify`, `profile_visibility`, `default_reading_visibility`, `default_annotation_visibility`, `default_shelf_visibility`, `resume_abandoned_readings`, `new_collections_of_book`, `reader_fetch_ahead`, `reader_fetch_behind`, `single_key_shortcuts`, `shortcut_keys`, `motion`, `theme`, `color_scheme`, `interface_language`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `default_document_others_may_identify`, `profile_visibility`, `default_reading_visibility`, `default_annotation_visibility`, `default_shelf_visibility`, `resume_abandoned_readings`, `new_collections_of_book`, `reader_fetch_ahead`, `reader_fetch_behind`, `single_key_shortcuts`, `shortcut_keys`, `motion`, `theme`, `color_scheme`, `interface_language`, `user_id` FROM `user_settings`;
-- drop "user_settings" table after copying rows
DROP TABLE `user_settings`;
-- rename temporary table "new_user_settings" to "user_settings"
ALTER TABLE `new_user_settings` RENAME TO `user_settings`;
-- create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
