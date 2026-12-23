-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_annotations" table
CREATE TABLE `new_annotations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `motivation` text NOT NULL, `visibility` text NOT NULL DEFAULT ('private'), `body` text NULL, `unit_id` text NOT NULL, `cfi` text NULL, `exact` text NULL, `prefix` text NULL, `suffix` text NULL, `progression` real NOT NULL, `total_progression` real NOT NULL, `document_id` uuid NULL, `removed_document_id` uuid NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `annotations_documents_annotations` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE RESTRICT, CONSTRAINT `annotations_removed_documents_annotations` FOREIGN KEY (`removed_document_id`) REFERENCES `removed_documents` (`id`) ON DELETE RESTRICT, CONSTRAINT `annotations_users_annotations` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE, CONSTRAINT `annotation_bookmark_private` CHECK (motivation <> 'bookmarking' OR visibility = 'private'), CONSTRAINT `annotation_highlight_quotes` CHECK (motivation <> 'highlighting' OR exact IS NOT NULL), CONSTRAINT `annotation_one_document` CHECK (1 = (document_id IS NOT NULL) + (removed_document_id IS NOT NULL)));
-- copy rows from old table "annotations" to new temporary table "new_annotations"
INSERT INTO `new_annotations` (`id`, `created_at`, `updated_at`, `motivation`, `visibility`, `body`, `unit_id`, `cfi`, `exact`, `prefix`, `suffix`, `progression`, `total_progression`, `document_id`, `removed_document_id`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `motivation`, `visibility`, `body`, `unit_id`, `cfi`, `exact`, `prefix`, `suffix`, `progression`, `total_progression`, `document_id`, `removed_document_id`, `user_id` FROM `annotations`;
-- create "collection_entries" table
CREATE TABLE `collection_entries` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `annotation_id` uuid NOT NULL, `collection_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `collection_entries_annotations_collection_entries` FOREIGN KEY (`annotation_id`) REFERENCES `annotations` (`id`) ON DELETE CASCADE, CONSTRAINT `collection_entries_annotation_collections_entries` FOREIGN KEY (`collection_id`) REFERENCES `annotation_collections` (`id`) ON DELETE CASCADE);
-- put each highlight in the collection it was in, as of when it was made, and keep the entry's id from it, a UUIDv7 of that time
INSERT INTO `collection_entries` (`id`, `created_at`, `updated_at`, `annotation_id`, `collection_id`) SELECT `id`, `created_at`, `created_at`, `id`, `collection_id` FROM `annotations` WHERE `collection_id` IS NOT NULL;
-- create index "collectionentry_collection_id_annotation_id" to table: "collection_entries"
CREATE UNIQUE INDEX `collectionentry_collection_id_annotation_id` ON `collection_entries` (`collection_id`, `annotation_id`);
-- create index "collectionentry_collection_id_created_at" to table: "collection_entries"
CREATE INDEX `collectionentry_collection_id_created_at` ON `collection_entries` (`collection_id`, `created_at`);
-- create index "collectionentry_annotation_id" to table: "collection_entries"
CREATE INDEX `collectionentry_annotation_id` ON `collection_entries` (`annotation_id`);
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
-- create index "annotation_removed_document_id" to table: "annotations"
CREATE INDEX `annotation_removed_document_id` ON `annotations` (`removed_document_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
