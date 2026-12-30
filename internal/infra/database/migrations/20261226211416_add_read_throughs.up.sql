-- create "read_throughs" table
CREATE TABLE `read_throughs` (`id` uuid NOT NULL, `created_at` datetime NOT NULL, `updated_at` datetime NOT NULL, `started_on` text NULL, `finished_on` text NULL, `reading_id` uuid NOT NULL, PRIMARY KEY (`id`), CONSTRAINT `read_throughs_readings_read_throughs` FOREIGN KEY (`reading_id`) REFERENCES `readings` (`id`) ON DELETE CASCADE);
-- create index "readthrough_reading_id" to table: "read_throughs"
CREATE INDEX `readthrough_reading_id` ON `read_throughs` (`reading_id`);
