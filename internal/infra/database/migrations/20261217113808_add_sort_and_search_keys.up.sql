-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_expressions" table
CREATE TABLE `new_expressions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `date` text NULL, `date_sort` integer NULL, `title_key` text NULL, `title` text NULL, `sort_title` text NULL, `language` text NOT NULL DEFAULT ('und'), `work_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `expressions_works_expressions` FOREIGN KEY (`work_id`) REFERENCES `works` (`id`) ON DELETE CASCADE);
-- copy rows from old table "expressions" to new temporary table "new_expressions"
INSERT INTO `new_expressions` (`id`, `created_at`, `updated_at`, `date`, `date_sort`, `title`, `sort_title`, `language`, `work_id`) SELECT `id`, `created_at`, `updated_at`, `date`, `date_sort`, `title`, `sort_title`, `language`, `work_id` FROM `expressions`;
-- drop "expressions" table after copying rows
DROP TABLE `expressions`;
-- rename temporary table "new_expressions" to "expressions"
ALTER TABLE `new_expressions` RENAME TO `expressions`;
-- create index "expression_date_sort" to table: "expressions"
CREATE INDEX `expression_date_sort` ON `expressions` (`date_sort`);
-- create index "expression_title_key" to table: "expressions"
CREATE INDEX `expression_title_key` ON `expressions` (`title_key`);
-- create "new_manifestations" table
CREATE TABLE `new_manifestations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `publication_date` text NULL, `publication_date_sort` integer NULL, `title_key` text NULL, `sort_key` text NULL, `title` text NOT NULL, `subtitle` text NULL, `part_number` text NULL, `part_name` text NULL, `sort_title` text NULL, `edition_statement` text NULL, `description` text NULL, `format` text NULL, PRIMARY KEY (`id`));
-- copy rows from old table "manifestations" to new temporary table "new_manifestations"
INSERT INTO `new_manifestations` (`id`, `created_at`, `updated_at`, `publication_date`, `publication_date_sort`, `title`, `subtitle`, `part_number`, `part_name`, `sort_title`, `edition_statement`, `description`, `format`) SELECT `id`, `created_at`, `updated_at`, `publication_date`, `publication_date_sort`, `title`, `subtitle`, `part_number`, `part_name`, `sort_title`, `edition_statement`, `description`, `format` FROM `manifestations`;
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
-- create "new_agents" table
CREATE TABLE `new_agents` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `begin_date` text NULL, `begin_date_sort` integer NULL, `end_date` text NULL, `end_date_sort` integer NULL, `name_key` text NULL, `sort_name_key` text NULL, `sort_key` text NULL, `kind` text NOT NULL DEFAULT ('person'), `name` text NOT NULL, `sort_name` text NULL, `fuller_name` text NULL, `gender` text NULL, `description` text NULL, `begin_country_id` text NULL, `end_country_id` text NULL, PRIMARY KEY (`id`), CONSTRAINT `agents_countries_begun_agents` FOREIGN KEY (`begin_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL, CONSTRAINT `agents_countries_ended_agents` FOREIGN KEY (`end_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL);
-- copy rows from old table "agents" to new temporary table "new_agents"
INSERT INTO `new_agents` (`id`, `created_at`, `updated_at`, `begin_date`, `begin_date_sort`, `end_date`, `end_date_sort`, `name_key`, `sort_name_key`, `kind`, `name`, `sort_name`, `fuller_name`, `gender`, `description`, `begin_country_id`, `end_country_id`) SELECT `id`, `created_at`, `updated_at`, `begin_date`, `begin_date_sort`, `end_date`, `end_date_sort`, `name_key`, `sort_name_key`, `kind`, `name`, `sort_name`, `fuller_name`, `gender`, `description`, `begin_country_id`, `end_country_id` FROM `agents`;
-- drop "agents" table after copying rows
DROP TABLE `agents`;
-- rename temporary table "new_agents" to "agents"
ALTER TABLE `new_agents` RENAME TO `agents`;
-- create index "agent_begin_date_sort" to table: "agents"
CREATE INDEX `agent_begin_date_sort` ON `agents` (`begin_date_sort`);
-- create index "agent_end_date_sort" to table: "agents"
CREATE INDEX `agent_end_date_sort` ON `agents` (`end_date_sort`);
-- create index "agent_name_key" to table: "agents"
CREATE INDEX `agent_name_key` ON `agents` (`name_key`);
-- create index "agent_sort_name_key" to table: "agents"
CREATE INDEX `agent_sort_name_key` ON `agents` (`sort_name_key`);
-- create index "agent_sort_key" to table: "agents"
CREATE INDEX `agent_sort_key` ON `agents` (`sort_key`);
-- create "new_works" table
CREATE TABLE `new_works` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `origin_date` text NULL, `origin_date_sort` integer NULL, `title_key` text NULL, `sort_key` text NULL, `title` text NOT NULL, `sort_title` text NULL, `description` text NULL, `original_language` text NULL, `origin_country_id` text NULL, PRIMARY KEY (`id`), CONSTRAINT `works_countries_origin_works` FOREIGN KEY (`origin_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL);
-- copy rows from old table "works" to new temporary table "new_works"
INSERT INTO `new_works` (`id`, `created_at`, `updated_at`, `origin_date`, `origin_date_sort`, `title_key`, `title`, `sort_title`, `description`, `original_language`, `origin_country_id`) SELECT `id`, `created_at`, `updated_at`, `origin_date`, `origin_date_sort`, `title_key`, `title`, `sort_title`, `description`, `original_language`, `origin_country_id` FROM `works`;
-- drop "works" table after copying rows
DROP TABLE `works`;
-- rename temporary table "new_works" to "works"
ALTER TABLE `new_works` RENAME TO `works`;
-- create index "work_origin_date_sort" to table: "works"
CREATE INDEX `work_origin_date_sort` ON `works` (`origin_date_sort`);
-- create index "work_title_key" to table: "works"
CREATE INDEX `work_title_key` ON `works` (`title_key`);
-- create index "work_sort_key" to table: "works"
CREATE INDEX `work_sort_key` ON `works` (`sort_key`);
-- approximate the keys of existing rows: SQL cannot run catalog.MatchKey, and the next write of a row sets its exact key
UPDATE `manifestations` SET `title_key` = lower(`title`), `sort_key` = lower(coalesce(nullif(`sort_title`, ''), `title`));
UPDATE `expressions` SET `title_key` = lower(`title`) WHERE `title` <> '';
UPDATE `works` SET `sort_key` = lower(coalesce(nullif(`sort_title`, ''), `title`));
UPDATE `agents` SET `sort_key` = lower(coalesce(nullif(`sort_name`, ''), `name`));
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
