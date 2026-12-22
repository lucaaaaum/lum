-- add column "typeface" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `typeface` text NULL;
-- add column "line_length" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `line_length` integer NULL;
-- add column "letter_spacing" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `letter_spacing` real NULL;
-- add column "word_spacing" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `word_spacing` real NULL;
-- add column "paragraph_spacing" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `paragraph_spacing` real NULL;
-- add column "margin_inline" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `margin_inline` integer NULL;
-- add column "margin_block" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `margin_block` integer NULL;
-- add column "text_align" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `text_align` text NULL;
-- add column "hyphenation" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `hyphenation` bool NULL;
-- add column "palette" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `palette` text NULL;
-- add column "text_color" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `text_color` text NULL;
-- add column "background_color" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `background_color` text NULL;
