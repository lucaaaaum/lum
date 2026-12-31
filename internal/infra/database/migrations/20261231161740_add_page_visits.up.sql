-- create "page_visits" table
CREATE TABLE `page_visits` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `page` integer NOT NULL, `started_at` datetime NOT NULL, `seconds` integer NOT NULL, `reading_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `page_visits_readings_page_visits` FOREIGN KEY (`reading_id`) REFERENCES `readings` (`id`) ON DELETE CASCADE);
-- create index "pagevisit_reading_id_page" to table: "page_visits"
CREATE INDEX `pagevisit_reading_id_page` ON `page_visits` (`reading_id`, `page`);
