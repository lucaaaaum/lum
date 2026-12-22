-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_annotations" table
CREATE TABLE `new_annotations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `motivation` text NOT NULL, `visibility` text NOT NULL DEFAULT ('private'), `body` text NULL, `unit_id` text NOT NULL, `cfi` text NULL, `exact` text NULL, `prefix` text NULL, `suffix` text NULL, `progression` real NOT NULL, `total_progression` real NOT NULL, `collection_id` uuid NULL, `document_id` uuid NOT NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `annotations_annotation_collections_annotations` FOREIGN KEY (`collection_id`) REFERENCES `annotation_collections` (`id`) ON DELETE SET NULL, CONSTRAINT `annotations_documents_annotations` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE CASCADE, CONSTRAINT `annotations_users_annotations` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE, CONSTRAINT `annotation_bookmark_private` CHECK (motivation <> 'bookmarking' OR visibility = 'private'), CONSTRAINT `annotation_bookmark_uncollected` CHECK (motivation <> 'bookmarking' OR collection_id IS NULL), CONSTRAINT `annotation_highlight_quotes` CHECK (motivation <> 'highlighting' OR exact IS NOT NULL));
-- copy rows from old table "annotations" to new temporary table "new_annotations"
INSERT INTO `new_annotations` (`id`, `created_at`, `updated_at`, `motivation`, `visibility`, `body`, `unit_id`, `cfi`, `exact`, `prefix`, `suffix`, `progression`, `total_progression`, `document_id`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `motivation`, `visibility`, `body`, `unit_id`, `cfi`, `exact`, `prefix`, `suffix`, `progression`, `total_progression`, `document_id`, `user_id` FROM `annotations`;
-- drop "annotations" table after copying rows
DROP TABLE `annotations`;
-- rename temporary table "new_annotations" to "annotations"
ALTER TABLE `new_annotations` RENAME TO `annotations`;
-- create index "annotation_document_id_user_id_total_progression" to table: "annotations"
CREATE INDEX `annotation_document_id_user_id_total_progression` ON `annotations` (`document_id`, `user_id`, `total_progression`);
-- create index "annotation_document_id_unit_id" to table: "annotations"
CREATE INDEX `annotation_document_id_unit_id` ON `annotations` (`document_id`, `unit_id`);
-- create index "annotation_user_id" to table: "annotations"
CREATE INDEX `annotation_user_id` ON `annotations` (`user_id`);
-- create index "annotation_collection_id_created_at" to table: "annotations"
CREATE INDEX `annotation_collection_id_created_at` ON `annotations` (`collection_id`, `created_at`);
-- create "annotation_collections" table
CREATE TABLE `annotation_collections` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `name_key` text NULL, `name` text NOT NULL, `color` text NOT NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `annotation_collections_users_annotation_collections` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- create index "annotationcollection_name_key" to table: "annotation_collections"
CREATE INDEX `annotationcollection_name_key` ON `annotation_collections` (`name_key`);
-- create index "annotationcollection_user_id_name" to table: "annotation_collections"
CREATE UNIQUE INDEX `annotationcollection_user_id_name` ON `annotation_collections` (`user_id`, `name`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
