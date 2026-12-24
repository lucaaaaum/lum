-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_documents" table
CREATE TABLE `new_documents` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `owner_note` text NULL, `original_filename` text NULL, `visibility` text NOT NULL DEFAULT ('private'), `downloadable` bool NOT NULL DEFAULT (true), `others_may_identify` bool NOT NULL DEFAULT (false), `file_id` uuid NOT NULL, `manifestation_id` uuid NULL, `owner_id` uuid NULL, PRIMARY KEY (`id`), CONSTRAINT `documents_files_documents` FOREIGN KEY (`file_id`) REFERENCES `files` (`id`) ON DELETE RESTRICT, CONSTRAINT `documents_manifestations_documents` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE SET NULL, CONSTRAINT `documents_users_documents` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE SET NULL);
-- copy rows from old table "documents" to new temporary table "new_documents"
INSERT INTO `new_documents` (`id`, `created_at`, `updated_at`, `owner_note`, `original_filename`, `visibility`, `downloadable`, `file_id`, `manifestation_id`, `owner_id`) SELECT `id`, `created_at`, `updated_at`, `owner_note`, `original_filename`, `visibility`, `downloadable`, `file_id`, `manifestation_id`, `owner_id` FROM `documents`;
-- drop "documents" table after copying rows
DROP TABLE `documents`;
-- rename temporary table "new_documents" to "documents"
ALTER TABLE `new_documents` RENAME TO `documents`;
-- add column "document_identification" to table: "system_settings"
ALTER TABLE `system_settings` ADD COLUMN `document_identification` text NULL;
-- create "new_user_settings" table
CREATE TABLE `new_user_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `default_document_visibility` text NOT NULL DEFAULT ('private'), `default_document_downloadable` bool NOT NULL DEFAULT (true), `default_document_others_may_identify` bool NOT NULL DEFAULT (false), `profile_visibility` text NOT NULL DEFAULT ('private'), `default_reading_visibility` text NOT NULL DEFAULT ('private'), `default_annotation_visibility` text NOT NULL DEFAULT ('private'), `default_shelf_visibility` text NOT NULL DEFAULT ('private'), `resume_abandoned_readings` bool NOT NULL DEFAULT (true), `new_collections_of_book` bool NOT NULL DEFAULT (false), `reader_fetch_ahead` integer NULL, `reader_fetch_behind` integer NULL, `single_key_shortcuts` bool NOT NULL DEFAULT (true), `shortcut_keys` json NULL, `motion` text NOT NULL DEFAULT ('system'), `theme` text NOT NULL DEFAULT ('paper'), `color_scheme` text NOT NULL DEFAULT ('system'), `interface_language` text NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_settings_users_settings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- copy rows from old table "user_settings" to new temporary table "new_user_settings"
INSERT INTO `new_user_settings` (`id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `default_reading_visibility`, `default_annotation_visibility`, `default_shelf_visibility`, `resume_abandoned_readings`, `new_collections_of_book`, `reader_fetch_ahead`, `reader_fetch_behind`, `single_key_shortcuts`, `shortcut_keys`, `motion`, `theme`, `color_scheme`, `interface_language`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `default_reading_visibility`, `default_annotation_visibility`, `default_shelf_visibility`, `resume_abandoned_readings`, `new_collections_of_book`, `reader_fetch_ahead`, `reader_fetch_behind`, `single_key_shortcuts`, `shortcut_keys`, `motion`, `theme`, `color_scheme`, `interface_language`, `user_id` FROM `user_settings`;
-- drop "user_settings" table after copying rows
DROP TABLE `user_settings`;
-- rename temporary table "new_user_settings" to "user_settings"
ALTER TABLE `new_user_settings` RENAME TO `user_settings`;
-- create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
