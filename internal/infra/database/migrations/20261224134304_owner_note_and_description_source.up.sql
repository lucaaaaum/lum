-- what the owner wrote about their copy keeps its text under its new name
ALTER TABLE `documents` RENAME COLUMN `description` TO `owner_note`;
-- add column "description_source" to table: "manifestations"
ALTER TABLE `manifestations` ADD COLUMN `description_source` text NULL;
-- add column "description_source" to table: "works"
ALTER TABLE `works` ADD COLUMN `description_source` text NULL;
-- only Open Library ever described a work; an edition's description may also
-- have come from its file, so its source stays unknown
UPDATE `works` SET `description_source` = 'openlibrary' WHERE `description` IS NOT NULL AND `description` <> '';
