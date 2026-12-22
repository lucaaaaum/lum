-- add column "agent_sources" to table: "system_settings"
ALTER TABLE `system_settings` ADD COLUMN `agent_sources` json NULL;
-- create "agent_identifiers" table
CREATE TABLE `agent_identifiers` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `scheme` text NOT NULL, `value` text NOT NULL, `agent_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `agent_identifiers_agents_identifiers` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE);
-- create index "agentidentifier_agent_id_scheme_value" to table: "agent_identifiers"
CREATE UNIQUE INDEX `agentidentifier_agent_id_scheme_value` ON `agent_identifiers` (`agent_id`, `scheme`, `value`);
-- create index "agentidentifier_scheme_value" to table: "agent_identifiers"
CREATE INDEX `agentidentifier_scheme_value` ON `agent_identifiers` (`scheme`, `value`);
-- create "agent_portraits" table
CREATE TABLE `agent_portraits` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `creator` text NULL, `license` text NULL, `license_url` text NULL, `source_url` text NULL, `source_name` text NULL, `media_type` text NOT NULL, `content` blob NOT NULL, `sha256` text NOT NULL, `width` integer NOT NULL, `height` integer NOT NULL, `profile_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `agent_portraits_agent_profiles_portrait` FOREIGN KEY (`profile_id`) REFERENCES `agent_profiles` (`id`) ON DELETE CASCADE);
-- create index "agent_portraits_profile_id_key" to table: "agent_portraits"
CREATE UNIQUE INDEX `agent_portraits_profile_id_key` ON `agent_portraits` (`profile_id`);
-- create "agent_profiles" table
CREATE TABLE `agent_profiles` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `found` bool NOT NULL DEFAULT (false), `looked_up_at` datetime NOT NULL, `agent_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `agent_profiles_agents_profile` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE);
-- create index "agent_profiles_agent_id_key" to table: "agent_profiles"
CREATE UNIQUE INDEX `agent_profiles_agent_id_key` ON `agent_profiles` (`agent_id`);
-- create "agent_profile_texts" table
CREATE TABLE `agent_profile_texts` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `creator` text NULL, `license` text NULL, `license_url` text NULL, `source_url` text NULL, `source_name` text NULL, `kind` text NOT NULL, `language` text NOT NULL, `text` text NOT NULL, `profile_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `agent_profile_texts_agent_profiles_texts` FOREIGN KEY (`profile_id`) REFERENCES `agent_profiles` (`id`) ON DELETE CASCADE);
-- create index "agentprofiletext_profile_id_kind_language" to table: "agent_profile_texts"
CREATE UNIQUE INDEX `agentprofiletext_profile_id_kind_language` ON `agent_profile_texts` (`profile_id`, `kind`, `language`);
