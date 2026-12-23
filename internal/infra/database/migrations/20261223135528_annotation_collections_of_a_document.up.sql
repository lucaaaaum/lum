-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_annotation_collections" table
CREATE TABLE `new_annotation_collections` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `name_key` text NULL, `name` text NOT NULL, `color` text NOT NULL, `document_id` uuid NULL, `removed_document_id` uuid NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `annotation_collections_documents_annotation_collections` FOREIGN KEY (`document_id`) REFERENCES `documents` (`id`) ON DELETE RESTRICT, CONSTRAINT `annotation_collections_removed_documents_annotation_collections` FOREIGN KEY (`removed_document_id`) REFERENCES `removed_documents` (`id`) ON DELETE RESTRICT, CONSTRAINT `annotation_collections_users_annotation_collections` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE, CONSTRAINT `annotation_collection_one_document` CHECK (document_id IS NULL OR removed_document_id IS NULL));
-- copy rows from old table "annotation_collections" to new temporary table "new_annotation_collections"
INSERT INTO `new_annotation_collections` (`id`, `created_at`, `updated_at`, `name_key`, `name`, `color`, `user_id`) SELECT `id`, `created_at`, `updated_at`, `name_key`, `name`, `color`, `user_id` FROM `annotation_collections`;
-- drop "annotation_collections" table after copying rows
DROP TABLE `annotation_collections`;
-- rename temporary table "new_annotation_collections" to "annotation_collections"
ALTER TABLE `new_annotation_collections` RENAME TO `annotation_collections`;
-- create index "annotationcollection_name_key" to table: "annotation_collections"
CREATE INDEX `annotationcollection_name_key` ON `annotation_collections` (`name_key`);
-- create index "annotationcollection_user_id_name" to table: "annotation_collections"
CREATE UNIQUE INDEX `annotationcollection_user_id_name` ON `annotation_collections` (`user_id`, `name`) WHERE document_id IS NULL AND removed_document_id IS NULL;
-- create index "annotationcollection_document_id_user_id_name" to table: "annotation_collections"
CREATE UNIQUE INDEX `annotationcollection_document_id_user_id_name` ON `annotation_collections` (`document_id`, `user_id`, `name`) WHERE document_id IS NOT NULL;
-- create index "annotationcollection_user_id_name_key" to table: "annotation_collections"
CREATE INDEX `annotationcollection_user_id_name_key` ON `annotation_collections` (`user_id`, `name_key`);
-- create index "annotationcollection_removed_document_id" to table: "annotation_collections"
CREATE INDEX `annotationcollection_removed_document_id` ON `annotation_collections` (`removed_document_id`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
