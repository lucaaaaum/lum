-- create "agents" table
CREATE TABLE `agents` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `begin_date` text NULL, `begin_date_sort` integer NULL, `end_date` text NULL, `end_date_sort` integer NULL, `kind` text NOT NULL DEFAULT ('person'), `name` text NOT NULL, `sort_name` text NULL, `fuller_name` text NULL, `gender` text NULL, `description` text NULL, `begin_country_id` text NULL, `end_country_id` text NULL, PRIMARY KEY (`id`), CONSTRAINT `agents_countries_begun_agents` FOREIGN KEY (`begin_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL, CONSTRAINT `agents_countries_ended_agents` FOREIGN KEY (`end_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL);
-- create index "agent_begin_date_sort" to table: "agents"
CREATE INDEX `agent_begin_date_sort` ON `agents` (`begin_date_sort`);
-- create index "agent_end_date_sort" to table: "agents"
CREATE INDEX `agent_end_date_sort` ON `agents` (`end_date_sort`);
-- create "agent_names" table
CREATE TABLE `agent_names` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `name` text NOT NULL, `sort_name` text NULL, `language` text NULL, `agent_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `agent_names_agents_variant_names` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE);
-- create index "agentname_agent_id_name" to table: "agent_names"
CREATE UNIQUE INDEX `agentname_agent_id_name` ON `agent_names` (`agent_id`, `name`);
-- create index "agentname_name" to table: "agent_names"
CREATE INDEX `agentname_name` ON `agent_names` (`name`);
-- create "agent_relations" table
CREATE TABLE `agent_relations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `begin_date` text NULL, `begin_date_sort` integer NULL, `end_date` text NULL, `end_date_sort` integer NULL, `type` text NOT NULL, `description` text NOT NULL DEFAULT (''), `source_id` uuid NOT NULL, `target_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `agent_relations_agents_outgoing_relations` FOREIGN KEY (`source_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `agent_relations_agents_incoming_relations` FOREIGN KEY (`target_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `agent_relation_not_self` CHECK (source_id <> target_id), CONSTRAINT `agent_relation_symmetric_order` CHECK (type NOT IN ('spouse_of', 'sibling_of', 'related_to') OR source_id < target_id));
-- create index "agentrelation_begin_date_sort" to table: "agent_relations"
CREATE INDEX `agentrelation_begin_date_sort` ON `agent_relations` (`begin_date_sort`);
-- create index "agentrelation_end_date_sort" to table: "agent_relations"
CREATE INDEX `agentrelation_end_date_sort` ON `agent_relations` (`end_date_sort`);
-- create index "agentrelation_source_id_target_id_type_description" to table: "agent_relations"
CREATE UNIQUE INDEX `agentrelation_source_id_target_id_type_description` ON `agent_relations` (`source_id`, `target_id`, `type`, `description`);
-- create "countries" table
CREATE TABLE `countries` (`id` text NOT NULL, `alpha3` text NOT NULL, `name` text NOT NULL, PRIMARY KEY (`id`));
-- create index "countries_alpha3_key" to table: "countries"
CREATE UNIQUE INDEX `countries_alpha3_key` ON `countries` (`alpha3`);
-- create "documents" table
CREATE TABLE `documents` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `description` text NULL, `original_filename` text NULL, `file_id` uuid NOT NULL, `manifestation_id` uuid NULL, `owner_id` uuid NULL, PRIMARY KEY (`id`), CONSTRAINT `documents_files_documents` FOREIGN KEY (`file_id`) REFERENCES `files` (`id`) ON DELETE RESTRICT, CONSTRAINT `documents_manifestations_documents` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE SET NULL, CONSTRAINT `documents_users_documents` FOREIGN KEY (`owner_id`) REFERENCES `users` (`id`) ON DELETE SET NULL);
-- create "expressions" table
CREATE TABLE `expressions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `date` text NULL, `date_sort` integer NULL, `title` text NULL, `sort_title` text NULL, `language` text NOT NULL DEFAULT ('und'), `work_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `expressions_works_expressions` FOREIGN KEY (`work_id`) REFERENCES `works` (`id`) ON DELETE CASCADE);
-- create index "expression_date_sort" to table: "expressions"
CREATE INDEX `expression_date_sort` ON `expressions` (`date_sort`);
-- create "expression_contributions" table
CREATE TABLE `expression_contributions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `role` text NOT NULL, `role_description` text NOT NULL DEFAULT (''), `credited_as` text NULL, `position` integer NULL, `agent_id` uuid NOT NULL, `expression_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `expression_contributions_agents_expression_contributions` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `expression_contributions_expressions_contributions` FOREIGN KEY (`expression_id`) REFERENCES `expressions` (`id`) ON DELETE CASCADE);
-- create index "expressioncontribution_agent_id_248411dc72ee38bae9ff399232b9bfec" to table: "expression_contributions"
CREATE UNIQUE INDEX `expressioncontribution_agent_id_248411dc72ee38bae9ff399232b9bfec` ON `expression_contributions` (`agent_id`, `expression_id`, `role`, `role_description`);
-- create "files" table
CREATE TABLE `files` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `path` text NOT NULL, `sha256` text NOT NULL, `size` integer NOT NULL, `media_type` text NOT NULL, PRIMARY KEY (`id`));
-- create index "files_path_key" to table: "files"
CREATE UNIQUE INDEX `files_path_key` ON `files` (`path`);
-- create index "files_sha256_key" to table: "files"
CREATE UNIQUE INDEX `files_sha256_key` ON `files` (`sha256`);
-- create "manifestations" table
CREATE TABLE `manifestations` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `publication_date` text NULL, `publication_date_sort` integer NULL, `title` text NOT NULL, `subtitle` text NULL, `part_number` text NULL, `part_name` text NULL, `sort_title` text NULL, `edition_statement` text NULL, `description` text NULL, `format` text NULL, PRIMARY KEY (`id`));
-- create index "manifestation_publication_date_sort" to table: "manifestations"
CREATE INDEX `manifestation_publication_date_sort` ON `manifestations` (`publication_date_sort`);
-- create "manifestation_contributions" table
CREATE TABLE `manifestation_contributions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `role` text NOT NULL, `role_description` text NOT NULL DEFAULT (''), `credited_as` text NULL, `position` integer NULL, `agent_id` uuid NOT NULL, `manifestation_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `manifestation_contributions_agents_manifestation_contributions` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `manifestation_contributions_manifestations_contributions` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE CASCADE);
-- create index "manifestationcontribution_agent_138c32fe4bea62e0a464c83989dbac11" to table: "manifestation_contributions"
CREATE UNIQUE INDEX `manifestationcontribution_agent_138c32fe4bea62e0a464c83989dbac11` ON `manifestation_contributions` (`agent_id`, `manifestation_id`, `role`, `role_description`);
-- create "manifestation_identifiers" table
CREATE TABLE `manifestation_identifiers` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `scheme` text NOT NULL, `identifier` text NOT NULL, `manifestation_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `manifestation_identifiers_manifestations_identifiers` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE CASCADE);
-- create index "manifestationidentifier_scheme_identifier" to table: "manifestation_identifiers"
CREATE UNIQUE INDEX `manifestationidentifier_scheme_identifier` ON `manifestation_identifiers` (`scheme`, `identifier`);
-- create "users" table
CREATE TABLE `users` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `username` text NOT NULL, `name` text NULL, `bio` text NULL, PRIMARY KEY (`id`));
-- create index "users_username_key" to table: "users"
CREATE UNIQUE INDEX `users_username_key` ON `users` (`username`);
-- create "user_passwords" table
CREATE TABLE `user_passwords` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `hash` text NOT NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `user_passwords_users_password` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- create index "user_passwords_user_id_key" to table: "user_passwords"
CREATE UNIQUE INDEX `user_passwords_user_id_key` ON `user_passwords` (`user_id`);
-- create "works" table
CREATE TABLE `works` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `origin_date` text NULL, `origin_date_sort` integer NULL, `title` text NOT NULL, `sort_title` text NULL, `description` text NULL, `original_language` text NULL, `origin_country_id` text NULL, PRIMARY KEY (`id`), CONSTRAINT `works_countries_origin_works` FOREIGN KEY (`origin_country_id`) REFERENCES `countries` (`id`) ON DELETE SET NULL);
-- create index "work_origin_date_sort" to table: "works"
CREATE INDEX `work_origin_date_sort` ON `works` (`origin_date_sort`);
-- create "work_contributions" table
CREATE TABLE `work_contributions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `role` text NOT NULL, `role_description` text NOT NULL DEFAULT (''), `credited_as` text NULL, `position` integer NULL, `agent_id` uuid NOT NULL, `work_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `work_contributions_agents_work_contributions` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `work_contributions_works_contributions` FOREIGN KEY (`work_id`) REFERENCES `works` (`id`) ON DELETE CASCADE);
-- create index "workcontribution_agent_id_work_id_role_role_description" to table: "work_contributions"
CREATE UNIQUE INDEX `workcontribution_agent_id_work_id_role_role_description` ON `work_contributions` (`agent_id`, `work_id`, `role`, `role_description`);
-- create "agent_nationalities" table
CREATE TABLE `agent_nationalities` (`agent_id` uuid NOT NULL, `country_id` text NOT NULL, PRIMARY KEY (`agent_id`, `country_id`), CONSTRAINT `agent_nationalities_agent_id` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `agent_nationalities_country_id` FOREIGN KEY (`country_id`) REFERENCES `countries` (`id`) ON DELETE CASCADE);
-- create "agent_residence_countries" table
CREATE TABLE `agent_residence_countries` (`agent_id` uuid NOT NULL, `country_id` text NOT NULL, PRIMARY KEY (`agent_id`, `country_id`), CONSTRAINT `agent_residence_countries_agent_id` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `agent_residence_countries_country_id` FOREIGN KEY (`country_id`) REFERENCES `countries` (`id`) ON DELETE CASCADE);
-- create "expression_manifestations" table
CREATE TABLE `expression_manifestations` (`expression_id` uuid NOT NULL, `manifestation_id` uuid NOT NULL, PRIMARY KEY (`expression_id`, `manifestation_id`), CONSTRAINT `expression_manifestations_expression_id` FOREIGN KEY (`expression_id`) REFERENCES `expressions` (`id`) ON DELETE CASCADE, CONSTRAINT `expression_manifestations_manifestation_id` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE CASCADE);
-- create "manifestation_contribution_publication_countries" table
CREATE TABLE `manifestation_contribution_publication_countries` (`manifestation_contribution_id` uuid NOT NULL, `country_id` text NOT NULL, PRIMARY KEY (`manifestation_contribution_id`, `country_id`), CONSTRAINT `manifestation_contribution_publ_977a350e6b270b111aff1963977defaf` FOREIGN KEY (`manifestation_contribution_id`) REFERENCES `manifestation_contributions` (`id`) ON DELETE CASCADE, CONSTRAINT `manifestation_contribution_publication_countries_country_id` FOREIGN KEY (`country_id`) REFERENCES `countries` (`id`) ON DELETE CASCADE);
