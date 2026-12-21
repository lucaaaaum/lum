-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_shelves" table
CREATE TABLE `new_shelves` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `name_key` text NULL, `name` text NOT NULL, `description` text NULL, `visibility` text NOT NULL DEFAULT ('private'), `owner_id` uuid NULL, PRIMARY KEY (`id`), CONSTRAINT `shelves_users_shelves` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE CASCADE, CONSTRAINT `shelf_instance_public` CHECK (owner_id IS NOT NULL OR visibility = 'public'));
-- copy rows from old table "shelves" to new temporary table "new_shelves"
INSERT INTO `new_shelves` (`id`, `created_at`, `updated_at`, `name_key`, `name`, `description`, `visibility`, `owner_id`) SELECT `id`, `created_at`, `updated_at`, lower(`name`), `name`, `description`, `visibility`, `owner_id` FROM `shelves`;
-- drop "shelves" table after copying rows
DROP TABLE `shelves`;
-- rename temporary table "new_shelves" to "shelves"
ALTER TABLE `new_shelves` RENAME TO `shelves`;
-- create index "shelf_name_key" to table: "shelves"
CREATE INDEX `shelf_name_key` ON `shelves` (`name_key`);
-- create index "shelf_owner_id_name" to table: "shelves"
CREATE INDEX `shelf_owner_id_name` ON `shelves` (`owner_id`, `name`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
