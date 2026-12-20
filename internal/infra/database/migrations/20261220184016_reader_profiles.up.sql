-- create "reader_profiles" table
CREATE TABLE `reader_profiles` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `name` text NOT NULL, `flow` text NULL, `fetch_ahead` integer NULL, `fetch_behind` integer NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `reader_profiles_users_reader_profiles` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- create index "readerprofile_user_id_name" to table: "reader_profiles"
CREATE UNIQUE INDEX `readerprofile_user_id_name` ON `reader_profiles` (`user_id`, `name`);
