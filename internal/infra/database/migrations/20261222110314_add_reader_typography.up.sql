-- add column "font_size" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `font_size` integer NULL;
-- add column "line_height" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `line_height` real NULL;
