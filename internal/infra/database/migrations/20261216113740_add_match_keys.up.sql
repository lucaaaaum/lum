-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_agents" table
CREATE TABLE `new_agents` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `begin_date` text NULL, `begin_date_sort` integer NULL, `end_date` text NULL, `end_date_sort` integer NULL, `name_key` text NULL, `sort_name_key` text NULL, `kind` text NOT NULL DEFAULT ('person'), `name` text NOT NULL, `sort_name` text NULL, `fuller_name` text NULL, `gender` text NULL, `description` text NULL, `begin_country_id` text NULL, `end_country_id` text NULL, PRIMARY KEY (`id`), CONSTRAINT `agents_countries_begun_agents` FOREIGN KEY (`begin_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL, CONSTRAINT `agents_countries_ended_agents` FOREIGN KEY (`end_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL);
-- copy rows from old table "agents" to new temporary table "new_agents"
INSERT INTO `new_agents` (`id`, `created_at`, `updated_at`, `begin_date`, `begin_date_sort`, `end_date`, `end_date_sort`, `kind`, `name`, `sort_name`, `fuller_name`, `gender`, `description`, `begin_country_id`, `end_country_id`) SELECT `id`, `created_at`, `updated_at`, `begin_date`, `begin_date_sort`, `end_date`, `end_date_sort`, `kind`, `name`, `sort_name`, `fuller_name`, `gender`, `description`, `begin_country_id`, `end_country_id` FROM `agents`;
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
-- create "new_agent_names" table
CREATE TABLE `new_agent_names` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `name_key` text NULL, `name` text NOT NULL, `sort_name` text NULL, `language` text NULL, `agent_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `agent_names_agents_variant_names` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE);
-- copy rows from old table "agent_names" to new temporary table "new_agent_names"
INSERT INTO `new_agent_names` (`id`, `created_at`, `updated_at`, `name`, `sort_name`, `language`, `agent_id`) SELECT `id`, `created_at`, `updated_at`, `name`, `sort_name`, `language`, `agent_id` FROM `agent_names`;
-- drop "agent_names" table after copying rows
DROP TABLE `agent_names`;
-- rename temporary table "new_agent_names" to "agent_names"
ALTER TABLE `new_agent_names` RENAME TO `agent_names`;
-- create index "agentname_name_key" to table: "agent_names"
CREATE INDEX `agentname_name_key` ON `agent_names` (`name_key`);
-- create index "agentname_agent_id_name" to table: "agent_names"
CREATE UNIQUE INDEX `agentname_agent_id_name` ON `agent_names` (`agent_id`, `name`);
-- create index "agentname_name" to table: "agent_names"
CREATE INDEX `agentname_name` ON `agent_names` (`name`);
-- create "new_works" table
CREATE TABLE `new_works` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `origin_date` text NULL, `origin_date_sort` integer NULL, `title_key` text NULL, `title` text NOT NULL, `sort_title` text NULL, `description` text NULL, `original_language` text NULL, `origin_country_id` text NULL, PRIMARY KEY (`id`), CONSTRAINT `works_countries_origin_works` FOREIGN KEY (`origin_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL);
-- copy rows from old table "works" to new temporary table "new_works"
INSERT INTO `new_works` (`id`, `created_at`, `updated_at`, `origin_date`, `origin_date_sort`, `title`, `sort_title`, `description`, `original_language`, `origin_country_id`) SELECT `id`, `created_at`, `updated_at`, `origin_date`, `origin_date_sort`, `title`, `sort_title`, `description`, `original_language`, `origin_country_id` FROM `works`;
-- drop "works" table after copying rows
DROP TABLE `works`;
-- rename temporary table "new_works" to "works"
ALTER TABLE `new_works` RENAME TO `works`;
-- create index "work_origin_date_sort" to table: "works"
CREATE INDEX `work_origin_date_sort` ON `works` (`origin_date_sort`);
-- create index "work_title_key" to table: "works"
CREATE INDEX `work_title_key` ON `works` (`title_key`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
