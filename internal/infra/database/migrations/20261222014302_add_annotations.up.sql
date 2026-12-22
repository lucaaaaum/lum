-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- add column "annotation_visibility" to table: "system_settings"
ALTER TABLE `system_settings` ADD COLUMN `annotation_visibility` text NULL;
-- create "new_user_settings" table
CREATE TABLE `new_user_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `default_document_visibility` text NOT NULL DEFAULT ('private'), `default_document_downloadable` bool NOT NULL DEFAULT (true), `profile_visibility` text NOT NULL DEFAULT ('private'), `default_reading_visibility` text NOT NULL DEFAULT ('private'), `default_annotation_visibility` text NOT NULL DEFAULT ('private'), `default_shelf_visibility` text NOT NULL DEFAULT ('private'), `resume_abandoned_readings` bool NOT NULL DEFAULT (true), `reader_fetch_ahead` integer NULL, `reader_fetch_behind` integer NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_settings_users_settings` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- copy rows from old table "user_settings" to new temporary table "new_user_settings"
INSERT INTO `new_user_settings` (`id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `default_reading_visibility`, `default_shelf_visibility`, `resume_abandoned_readings`, `reader_fetch_ahead`, `reader_fetch_behind`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `default_document_visibility`, `default_document_downloadable`, `profile_visibility`, `default_reading_visibility`, `default_shelf_visibility`, `resume_abandoned_readings`, `reader_fetch_ahead`, `reader_fetch_behind`, `user_id` FROM `user_settings`;
-- drop "user_settings" table after copying rows
DROP TABLE `user_settings`;
-- rename temporary table "new_user_settings" to "user_settings"
ALTER TABLE `new_user_settings` RENAME TO `user_settings`;
-- create index "user_settings_user_id_key" to table: "user_settings"
CREATE UNIQUE INDEX `user_settings_user_id_key` ON `user_settings` (`user_id`);
-- create "annotations" table
CREATE TABLE `annotations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `motivation` text NOT NULL, `visibility` text NOT NULL DEFAULT ('private'), `body` text NULL, `unit_id` text NOT NULL, `cfi` text NULL, `exact` text NULL, `prefix` text NULL, `suffix` text NULL, `progression` real NOT NULL, `total_progression` real NOT NULL, `document_id` uuid NOT NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `annotations_documents_annotations` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE, CONSTRAINT `annotations_users_annotations` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE, CONSTRAINT `annotation_bookmark_private` CHECK (motivation <> 'bookmarking' OR visibility = 'private'), CONSTRAINT `annotation_highlight_quotes` CHECK (motivation <> 'highlighting' OR exact IS NOT NULL));
-- create index "annotation_document_id_user_id_total_progression" to table: "annotations"
CREATE INDEX `annotation_document_id_user_id_total_progression` ON `annotations` (`document_id`, `user_id`, `total_progression`);
-- create index "annotation_document_id_unit_id" to table: "annotations"
CREATE INDEX `annotation_document_id_unit_id` ON `annotations` (`document_id`, `unit_id`);
-- create index "annotation_user_id" to table: "annotations"
CREATE INDEX `annotation_user_id` ON `annotations` (`user_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
