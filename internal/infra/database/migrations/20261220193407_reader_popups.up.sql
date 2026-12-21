-- add column "note_popups" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `note_popups` bool NULL;
-- add column "link_popups" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `link_popups` bool NULL;
-- add column "external_link_popups" to table: "reader_profiles"
ALTER TABLE `reader_profiles` ADD COLUMN `external_link_popups` bool NULL;
