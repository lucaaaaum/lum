-- create "system_settings" table
CREATE TABLE `system_settings` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `registration` text NULL, `user_visibility` text NULL, `document_download` text NULL, `library_layout` text NULL, `library_template` text NULL, `metadata_sources` json NULL, PRIMARY KEY (`id`));
