-- add column "reader_fetch_ahead" to table: "user_settings"
ALTER TABLE `user_settings` ADD COLUMN `reader_fetch_ahead` integer NULL;
-- add column "reader_fetch_behind" to table: "user_settings"
ALTER TABLE `user_settings` ADD COLUMN `reader_fetch_behind` integer NULL;
-- add column "reader_fetch_ahead" to table: "system_settings"
ALTER TABLE `system_settings` ADD COLUMN `reader_fetch_ahead` integer NULL;
-- add column "reader_fetch_behind" to table: "system_settings"
ALTER TABLE `system_settings` ADD COLUMN `reader_fetch_behind` integer NULL;
