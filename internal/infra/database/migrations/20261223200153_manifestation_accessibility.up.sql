-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_manifestations" table
CREATE TABLE `new_manifestations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `publication_date` text NULL, `publication_date_sort` integer NULL, `title_key` text NULL, `sort_key` text NULL, `title` text NOT NULL, `subtitle` text NULL, `part_number` text NULL, `part_name` text NULL, `sort_title` text NULL, `edition_statement` text NULL, `description` text NULL, `format` text NULL, `accessibility` json NULL, `readable_without_sight` bool NOT NULL DEFAULT (false), `prerecorded_audio` bool NOT NULL DEFAULT (false), `hazard_free` bool NOT NULL DEFAULT (false), PRIMARY KEY (`id`));
-- copy rows from old table "manifestations" to new temporary table "new_manifestations"
INSERT INTO `new_manifestations` (`id`, `created_at`, `updated_at`, `publication_date`, `publication_date_sort`, `title_key`, `sort_key`, `title`, `subtitle`, `part_number`, `part_name`, `sort_title`, `edition_statement`, `description`, `format`) SELECT `id`, `created_at`, `updated_at`, `publication_date`, `publication_date_sort`, `title_key`, `sort_key`, `title`, `subtitle`, `part_number`, `part_name`, `sort_title`, `edition_statement`, `description`, `format` FROM `manifestations`;
-- drop "manifestations" table after copying rows
DROP TABLE `manifestations`;
-- rename temporary table "new_manifestations" to "manifestations"
ALTER TABLE `new_manifestations` RENAME TO `manifestations`;
-- create index "manifestation_publication_date_sort" to table: "manifestations"
CREATE INDEX `manifestation_publication_date_sort` ON `manifestations` (`publication_date_sort`);
-- create index "manifestation_title_key" to table: "manifestations"
CREATE INDEX `manifestation_title_key` ON `manifestations` (`title_key`);
-- create index "manifestation_sort_key" to table: "manifestations"
CREATE INDEX `manifestation_sort_key` ON `manifestations` (`sort_key`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
