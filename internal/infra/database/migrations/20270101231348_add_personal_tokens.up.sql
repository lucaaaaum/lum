-- create "personal_tokens" table
CREATE TABLE `personal_tokens` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `token_hash` text NOT NULL, `label` text NOT NULL, `expires_at` datetime NULL, `last_used_at` datetime NULL, `user_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `personal_tokens_users_personal_tokens` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE);
-- create index "personal_tokens_token_hash_key" to table: "personal_tokens"
CREATE UNIQUE INDEX `personal_tokens_token_hash_key` ON `personal_tokens` (`token_hash`);
-- create index "personaltoken_user_id" to table: "personal_tokens"
CREATE INDEX `personaltoken_user_id` ON `personal_tokens` (`user_id`);
