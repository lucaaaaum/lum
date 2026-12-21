-- disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- create "new_expression_contributions" table
CREATE TABLE `new_expression_contributions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `role` text NOT NULL, `role_description` text NOT NULL DEFAULT (''), `relator_code` text NOT NULL DEFAULT (''), `credited_as` text NULL, `position` integer NULL, `agent_id` uuid NOT NULL, `expression_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `expression_contributions_agents_expression_contributions` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `expression_contributions_expressions_contributions` FOREIGN KEY (`expression_id`) REFERENCES `expressions` (`id`) ON DELETE CASCADE);
-- copy rows from old table "expression_contributions" to new temporary table "new_expression_contributions"
INSERT INTO `new_expression_contributions` (`id`, `created_at`, `updated_at`, `role`, `role_description`, `credited_as`, `position`, `agent_id`, `expression_id`) SELECT `id`, `created_at`, `updated_at`, `role`, `role_description`, `credited_as`, `position`, `agent_id`, `expression_id` FROM `expression_contributions`;
-- drop "expression_contributions" table after copying rows
DROP TABLE `expression_contributions`;
-- rename temporary table "new_expression_contributions" to "expression_contributions"
ALTER TABLE `new_expression_contributions` RENAME TO `expression_contributions`;
-- create index "expressioncontribution_agent_id_4a256584a396e15716a53da9485a5c3b" to table: "expression_contributions"
CREATE UNIQUE INDEX `expressioncontribution_agent_id_4a256584a396e15716a53da9485a5c3b` ON `expression_contributions` (`agent_id`, `expression_id`, `role`, `role_description`, `relator_code`);
-- create "new_manifestation_contributions" table
CREATE TABLE `new_manifestation_contributions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `role` text NOT NULL, `role_description` text NOT NULL DEFAULT (''), `relator_code` text NOT NULL DEFAULT (''), `credited_as` text NULL, `position` integer NULL, `agent_id` uuid NOT NULL, `manifestation_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `manifestation_contributions_agents_manifestation_contributions` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `manifestation_contributions_manifestations_contributions` FOREIGN KEY (`manifestation_id`) REFERENCES `manifestations` (`id`) ON DELETE CASCADE);
-- copy rows from old table "manifestation_contributions" to new temporary table "new_manifestation_contributions"
INSERT INTO `new_manifestation_contributions` (`id`, `created_at`, `updated_at`, `role`, `role_description`, `credited_as`, `position`, `agent_id`, `manifestation_id`) SELECT `id`, `created_at`, `updated_at`, `role`, `role_description`, `credited_as`, `position`, `agent_id`, `manifestation_id` FROM `manifestation_contributions`;
-- drop "manifestation_contributions" table after copying rows
DROP TABLE `manifestation_contributions`;
-- rename temporary table "new_manifestation_contributions" to "manifestation_contributions"
ALTER TABLE `new_manifestation_contributions` RENAME TO `manifestation_contributions`;
-- create index "manifestationcontribution_agent_de46cb2e91c6937e1a4ae9bcb94b9d47" to table: "manifestation_contributions"
CREATE UNIQUE INDEX `manifestationcontribution_agent_de46cb2e91c6937e1a4ae9bcb94b9d47` ON `manifestation_contributions` (`agent_id`, `manifestation_id`, `role`, `role_description`, `relator_code`);
-- create "new_work_contributions" table
CREATE TABLE `new_work_contributions` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `role` text NOT NULL, `role_description` text NOT NULL DEFAULT (''), `relator_code` text NOT NULL DEFAULT (''), `credited_as` text NULL, `position` integer NULL, `agent_id` uuid NOT NULL, `work_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `work_contributions_agents_work_contributions` FOREIGN KEY (`agent_id`) REFERENCES `agents` (`id`) ON DELETE CASCADE, CONSTRAINT `work_contributions_works_contributions` FOREIGN KEY (`work_id`) REFERENCES `works` (`id`) ON DELETE CASCADE);
-- copy rows from old table "work_contributions" to new temporary table "new_work_contributions"
INSERT INTO `new_work_contributions` (`id`, `created_at`, `updated_at`, `role`, `role_description`, `credited_as`, `position`, `agent_id`, `work_id`) SELECT `id`, `created_at`, `updated_at`, `role`, `role_description`, `credited_as`, `position`, `agent_id`, `work_id` FROM `work_contributions`;
-- drop "work_contributions" table after copying rows
DROP TABLE `work_contributions`;
-- rename temporary table "new_work_contributions" to "work_contributions"
ALTER TABLE `new_work_contributions` RENAME TO `work_contributions`;
-- create index "workcontribution_agent_id_work__c816c534a42506924bd74560f0ccf632" to table: "work_contributions"
CREATE UNIQUE INDEX `workcontribution_agent_id_work__c816c534a42506924bd74560f0ccf632` ON `work_contributions` (`agent_id`, `work_id`, `role`, `role_description`, `relator_code`);
-- enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
