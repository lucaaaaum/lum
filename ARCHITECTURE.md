# Architecture

## Project Structure

The project follows a [DDD (Domain-Driven Design)](https://en.wikipedia.org/wiki/Domain-driven_design) kind of pattern, with a clear separation of concerns between the domain, application, and infrastructure layers. We do not follow a strict DDD approach, but we do try to keep the domain layer free of infrastructure concerns.

The project is structured as follows:

- `cmd/`: Contains application entry points;
- `ent/`: Contains entities and the generated code for the database schema, using the [Ent framework](https://entgo.io/);
- `nix/`: Contains the Nix packages of lum and its interface, and the NixOS module (`services.lum`) that runs lum as a systemd service, with the virtual machine test that boots it;
- `web/`: Contains the web interface, a SvelteKit single-page application with shadcn-svelte components, in English and Portuguese (`web/messages`), in the language the account chose, else the one chosen on the device before signing in, else the browser's. It reads the API through a client typed from a copy of the OpenAPI document (`web/src/lib/api/openapi.json`), which a test keeps equal to what lum serves; It shows a choice, such as whether a document may be downloaded or who sees the account, only where the settings in force (`GET /system/settings/public`) leave it to the user, and otherwise leaves the control out; its uploads send no `downloadable`, so the user's default applies, which the settings screen changes; It lists documents as a grid of their covers, each fetched with the user's token only as it comes close to the screen, and a document without one shows its title and authors in its place; Above the grid, a search box and a panel of filters narrow the list (status, rating, shelves, authors, languages, format, who added it and whether it is identified), kept in the address so going back and sharing a link keep them; Its shelves screen (`/shelves`) lists the instance's shelves, the user's and others', each section paged on its own and searched by name, each shelf shows its Documents in the same grid, and its owner checks or unchecks, among the documents they see, searched and a page at a time, those it holds, and a document's screen puts it on the user's shelves or takes it off; It reads a `Document` in a full-screen reader (`/documents/{id}/read`) whose text is shown in a frame sandboxed without `allow-same-origin`, to which the interface hands every unit and resource it fetched with the user's token; The Go package `web` embeds its build, `web/build/site`, so the binary serves it;
- `internal/`: Contains the application code, organized into domain, application, and infrastructure layers;
    - `internal/domain/`: Contains the domain layer, which defines the core business logic and interfaces for the application and infrastructure layers;
    - `internal/application/`: Contains the application layer, which orchestrates the domain logic and handles application-specific concerns;
    - `internal/infra/`: Contains the infrastructure layer, which provides implementations for the domain and application layers, such as database access, file storage, and external services.

## Adherence to standards

Because the domains surrounding libraries are well established, we try to adhere to existing standards instead of coming up with our own designs. Each domain below lists the standards it follows.

## Domains

### Common

Rules shared by every entity, whatever its domain.

#### Domain Rules

- Every entity has a UUIDv7 primary key and `created_at` / `updated_at` timestamps, always in UTC;
- Every text field has a maximum length;
- Bibliographic dates (birth, publication…) are EDTF strings, not timestamps, because they are often partial or uncertain (`1564?`, `156X`). Each one has a sortable `<name>_sort` column, kept in sync automatically;
- Language fields only accept canonical BCP 47 tags (`pt-BR`, not `pt_br`), and `und` when the language is unknown;
- Validation and normalization run on every write, so no entity is saved in an invalid state.

#### Standards

- [UUID](https://www.rfc-editor.org/rfc/rfc9562) (RFC 9562): Primary keys, version 7;
- [RFC 3339](https://www.rfc-editor.org/rfc/rfc3339): Timestamps;
- [EDTF](https://www.loc.gov/standards/datetime/) (ISO 8601-2): Bibliographic dates;
- [BCP 47](https://www.rfc-editor.org/info/bcp47) (RFC 5646): Language tags.

### Documents

The Documents domain is responsible for managing files and their associated metadata. It provides the following entities:

- `File`: The stored bytes of a document, with their size, media type and SHA-256 digest. Identical uploads share one `File`;
- `Document`: What a user actually adds to the library: a `File`, plus an optional description, its owner, its visibility, whether it may be downloaded and the name the file was uploaded with;
- `Manifestation`: A concrete publication, such as a given publisher's 2019 paperback, with its title, publication date and identifiers. A `Document` embodies at most one `Manifestation`.
- `Work` and `Expression`: The abstract creation (*Dom Casmurro*) and one realization of it, such as the original Portuguese text or a given English translation. A `Manifestation` embodies an `Expression`, which realizes a `Work`;
- `Agent`: A person or an organization responsible for a work, an expression or a manifestation, linked to it through a contribution with a role (author, translator, publisher…).
- `Reading`: What a `User` keeps of reading a `Document`: where they stopped, how much of it they read and when, their status (`want_to_read`, `reading`, `read` or `abandoned`), their rating and who else sees it. One per user and `Document`, deleted with either.
- `Annotation`: A passage a `User` highlighted in a `Document`, with or without a note, or a place they bookmarked. Any number per user and `Document`, deleted with its user but not with the `Document`.
- `RemovedDocument`: What is left of a `Document` removed while it had annotations or annotation collections of its own: its title, its authors and the SHA-256 of its `File`, so their users still know which book they are about.
- `AnnotationCollection`: A group of the passages a `User` highlighted, with a name and a color, across every `Document` or within one `Document` alone. An `Annotation` is in at most one, and outlives it; the collection is deleted with its user, and one of a single `Document` outlives that `Document`, like its highlights.

#### Domain Rules

- The client sends a file (and an optional description, visibility and whether it may be downloaded), but only ever gets to see the `Document` entity;
- The user who uploads a file owns its `Document`. A `Document` is `private`, seen by its owner alone, or `public`, seen by every user of the instance, and never by anonymous visitors. An upload that does not choose takes the owner's default, private unless they change it;
- The administrator gets no exception, and a `Document` without an owner is seen by no one. A `Document` the user may not see is `404`, as if it did not exist;
- Only the owner changes a `Document` (its description, visibility and whether it may be downloaded). Another user gets `403` for a public one;
- `GET /documents/{id}/file/download` sends the whole file of a `Document` the user sees. Its owner may always download it; other users, the administrator included, follow the `documents.download` setting (see *System*): `allowed`, `forbidden`, or `owner_choice` (the default), where the owner decides per `Document`, which may be downloaded unless they change it or their default. An upload may choose it, as a change does, and one that does not takes the owner's default; the choice is kept under any setting and applies only under `owner_choice`. A user who may not gets `403`, and every `Document` tells the user whether they may (`can_download`). This keeps the original file inside the instance, not its content from being copied: it is no DRM;
- The download is named after the `Document`'s own catalog data, "Title - Author & Author" as calibre names files, or after the name it was uploaded with when it is uncataloged, with characters file systems forbid replaced by `_` and the extension of its media type;
- The file is sent after the transaction commits, so a long download holds no transaction open. It answers range requests, so an interrupted download resumes, and its ETag is the file's SHA-256, so a client revalidates its copy with `304` instead of downloading it again. Responses are never reused without asking the server, which checks each time that the user may still download the file;
- The client never sends a `Manifestation`. The upload links one from the file's own metadata instead, in the same transaction;
- Only EPUB and PDF files are accepted. The format is detected from the file's bytes, never from the declared `Content-Type` or the extension, and anything else is rejected with `415`;
- An upload larger than `LUM_MAX_UPLOAD_SIZE` (512 MiB by default) is rejected with `413` before it is read, or with `422` when the client sends it without a `Content-Length`;
- The `Document` keeps the name the file was uploaded with and returns it as `original_filename`; a name over 255 bytes is rejected with `422`;
- An upload whose SHA-256 digest matches an existing `File` reuses it, and nothing is written to storage;
- New files are stored as `uncataloged/<UUIDv7>.<ext>`, relative to the storage root (`LUM_DATA_DIR`), and a cataloged one is then moved into the library, by default as `Author/Work/Title (language, publisher, year).ext` (`Machado de Assis/Dom Casmurro/Dom Casmurro (pt, Garnier, 1899).epub`), so the directory reads as a library without lum:
  - the administrator changes the path with the `library.template` setting (see *System*), directories and a file name separated by `/` and mixing text with fields in braces: `{author}`, `{authors}` (all, joined by ` & `), `{work}`, `{title}`, `{subtitle}`, `{part}`, `{language}`, `{publisher}`, `{year}`, `{isbn}` and `{translator}`. The default is `{author}/{work}/{title}. {part} ({language}, {publisher}, {year})`. An invalid template in the configuration stops the boot with the reason;
  - text around a field the edition lacks goes with it, so a missing publisher gives `Dom Casmurro (pt, 1899)`, and none of the three gives `Dom Casmurro`;
  - `{author}` is the Work's first author, by `name` rather than `sort_name`, whose commas some tools mishandle; a Work without an author goes under the edition's compiler, or `Various`;
  - for an omnibus of several Works, `{work}` is the edition's own title, and `{author}` the first author of its first Work;
  - a second file of the same place gets a number: `Dom Casmurro (pt, Garnier, 1899) (2).epub`;
  - characters file systems forbid become `_`, and each name fits 255 bytes;
  - a `File` shared by several Documents follows the catalog of the oldest one that is cataloged;
- When the background lookup fills in what changes where a file belongs (a Work's authors, an edition's publisher or date), the files of every edition of that Work move with it;
- The `library.layout` setting chooses the layout: `organized` (the default) moves files whenever the catalog changes their place, `fixed` places a file once, when first cataloged, and never moves it again, and `flat` keeps every file under `uncataloged/`;
- On every start, unless the layout is `flat`, a background job walks the whole library and moves what is out of place, such as files stored under another template or before the layout existed. Files already in place are left alone;
- A file missing from storage is left where its `File` says it is, without failing the upload or the job;
- A move commits with the transaction: the file is first linked under its new path, and its old path is removed only after the commit, so a download started meanwhile still finds it. Directories left empty are removed;
- The storage never overwrites a file, never shows a partial write under the final name, and no path can escape its root;
- The disk is not part of the database transaction, so when the upload does not commit, the stored bytes are deleted;
- The API never exposes where a file is stored, because a shared `File` would reveal another user's choices;
- `DELETE /documents/{id}` removes a `Document`, which only its owner may do (`403` for others who see it). Its readings and its places on shelves go with it, while the annotations every user made on it, and the annotation collections that belong to it alone, stay theirs, on a `RemovedDocument`; the database refuses to delete a `Document` whose annotations or collections were not moved. Its `File` is deleted with the last `Document` that has it, and its bytes only after the commit. Catalog records stay, and are found again if the book is added again;
- The interface asks before removing a `Document`, saying how many annotations it has, from how many other users, and how many are the user's own (`GET /documents/{id}/annotations/summary`). Private annotations of others are never counted;
- Deleting a `Manifestation` unlinks its Documents, and deleting a user keeps their Documents without an owner;
- The metadata extractor reads an EPUB's embedded metadata (titles, contributors, languages, publisher, date, identifiers…) as the file declares it, without normalizing anything. It keeps every role each contributor declares, with the vocabulary it comes from, and whether the contributor came from Dublin Core's `creator` or `contributor` element. It reads EPUB 2 and EPUB 3 in one go, because many files mix both. PDFs are not read yet, so they stay uncataloged, and so does an EPUB whose metadata cannot be read;
- Before mapping, the metadata is cleaned: spaces are collapsed, empty values and duplicates are dropped, roles are read as MARC relator codes, whether the file writes the code or its term (a role from another vocabulary, or one that is no relator, counts as missing), a contributor with no role becomes the author (`aut`) when it came from `creator` and an unspecified contributor (`ctb`) otherwise, the same name in the same element is kept once with its roles merged, contributors that are programs (calibre, Sigil…) are dropped, placeholders such as "Unknown" or "Sem título" are dropped from titles, the publisher and names, language tags are canonicalized, timestamps are cut to a calendar date, and identifiers with an unknown scheme or a wrong check digit are dropped. ISBNs are converted to ISBN-13;
- A file whose identifiers (its ISBN first, then any other) match an existing `Manifestation` reuses it as it is. Otherwise a `Manifestation` is created with the file's title, subtitle, description, publication date and identifiers, and a file with no title stays uncataloged;
- Each role a contributor declares becomes a contribution at the level it affects: the author on the `Work`, the translator on the `Expression`, the publisher and the preface writer on the `Manifestation`. The illustrator, artist, photographer, colorist and unspecified contributors go to the `Work` when the file lists them as `creator`, and to the `Manifestation` otherwise; an editor goes to the `Expression` when the file names an author, and is the compiler of the `Manifestation` when it names none. A role with no place at its level is kept as a contributor with its MARC code;
- An `Agent` is reused when the file spells its name, or its sort name, the same way as an existing name, sort name or variant name of it, ignoring case, accents and punctuation. Similar names are never merged;
- A `Work` is reused when its title matches the same way and it shares an author with the file. A file with no author always gets a new `Work`;
- An `Expression` of that `Work` is reused when it has the file's language and the same translators, editors and other contributors of the text. A file with no language always gets a new `Expression`;
- Records found this way are never changed; only new ones get the file's data. Matching prefers a duplicate, which can be merged, over a wrong merge, which would spread to everything linked to it.
- A `Document` shows a summary of its `Manifestation`: its title, subtitle, publication date and the authors of the works it embodies;
- The catalog is read through `/manifestations`, `/works`, `/expressions` and `/agents`, each listed and read by id. A record shows a summary of the records linked to it (contributions with their agents, identifiers, the expressions and works of an edition), and what a record holds (the expressions of a work, the variant names and relations of an agent) is listed under it, such as `/works/{id}/expressions`. Other links are filters of the listings, such as `/manifestations?work_id=…` or `/works?agent_id=…&role=author`, where `agent_id` and `role` match the contributions at the listed record's own level;
- A user sees a catalog record only through a `Document` they may see: an edition through its Documents, an expression through its editions, a work through its expressions, and an agent through its credits on what the user sees, or through a relation to such an agent (a pseudonym, a relative). A private `Document` never reveals what the instance holds, and a record the user may not see is `404`;
- Listings sort by title or name, ignoring case, accents and punctuation, and using the sort title or sort name when there is one, so "O Alienista" sorts as "Alienista, O". Expressions sort by their work's title, then by language, so the translations of a work stay together;
- `q` finds a part of the title or name, ignoring case, accents and punctuation: a work also by the title of its expressions (a translated title), an agent also by its sort name and variant names, and an edition also by its ISBN however it is written;
- A `Document` is read through its publication, never by downloading its file: `GET /documents/{id}/publication` lists its units in reading order (each with its length in characters, whether it belongs to the main flow, the resources it needs and, for a page that keeps its layout, its size), whether they reflow or keep their layout, its table of contents and its resources (each with its media type, an image's size, and whether the reader loads it with its unit or as it comes close to the screen). Each unit and resource is then read on its own, at `/publication/units/{unit_id}` and `/publication/resources/{resource_id}`, with the identifiers the EPUB package gives them, or a PDF page's number;
- Every user who sees a `Document` may read it, whatever the download policy: reading part by part never hands over the original file. EPUB and PDF are read, and every `Document` tells whether it can be (`readable`); another format answers `404`, and a file that cannot be read as its format, such as a damaged or DRM-protected one or a PDF locked by a password, `422`;
- A PDF is read page by page: each page is a unit of its own, sent as a PDF holding that page alone, with the fonts and images it uses and without the actions a viewer would run when it opens, and the PDF's outline is its table of contents. Its pages are measured by their crop box, turned as they ask to be, in CSS pixels. A PDF that lists no text length counts every page alike towards progress, and its cover is not drawn yet. A PDF pdfcpu cannot validate is unreadable;
- A unit comes out safe to show inside lum's own pages: scripts, event handlers, `javascript:` links, SVG animations and elements that load other pages (`base`, `iframe`, `embed`, `meta http-equiv`…) are removed; references to the book's files become `data-lum-*` attributes naming the unit or resource (`data-lum-src="cover"`, `data-lum-unit="chapter2"`), and references to anything outside the book are dropped, so opening a book reveals nothing to a third party; an image without a declared size gets its file's;
- The publisher's stylesheets, `<style>` elements included, are wrapped in the `publisher` cascade layer, without their `!important`; their `@import`s are inlined, their `@namespace` rules kept ahead of the layer, and every file they refer to becomes `url("lum:<resource id>")`. Fonts the publisher obfuscated (OCF and Adobe font obfuscation) are restored; anything else `encryption.xml` lists is DRM, and unreadable;
- `GET /documents` lists the Documents the user sees, newest first, narrowed by any number of filters: a part of the title, of an author's name or of the uploaded file name (`q`), the authors of their works (`author_id`), the language of their text (`language`), the user's reading status, `none` standing for no status (`status`), the user's minimum rating (`min_rating`), the shelves they are on (`shelf_id`), their format (`format`), whether they are the user's own (`owner`), whether they are cataloged (`cataloged`) and, so a screen asks only about the Documents it shows, their ids (`id`). Every filter given must hold, a filter given several values holds when any of them does, and none takes more than 100. `GET /documents/languages` lists the languages of the Documents the user sees, and `GET /documents/authors` their authors, a page at a time and searched by name (`q`), so a library of any size offers them to filter by;
- `GET /documents/{id}/cover` sends the image on a `Document`'s cover, to every user who sees it, whatever the download policy. An EPUB's cover is the image its package marks as `cover-image` (EPUB 3), else the one its `cover` meta names (EPUB 2), else the first image whose identifier or file name says `cover`. A file without one, and a format lum cannot read, answer `404`;
- Units, resources and covers answer conditional requests, with the digest of the bytes sent as a strong ETag, so a reader that cached them gets `304`, while every request still checks that the user may see the `Document`;
- A user's reading of a `Document` they see is read with `GET /documents/{id}/reading`; one never saved answers with nothing read and the user's default visibility. Another user's `Document` they may not see is `404`, as for every operation on readings, and every `Document` carries the user's own status, rating and progress (`reading`);
- The reader saves where the user stopped with `PUT /documents/{id}/reading/position`, following Readium's Locator: the unit, an EPUB CFI and a short passage of text, which find the place again on a screen that breaks pages elsewhere, the fraction of the unit before it, and how much of the book has been read through the end of what the reader showed. Saving it records when it was read, so a device tells that another one read further since;
- The status moves on by itself as the position is saved: opening a book without a status, or one the user wants to read, marks it as `reading`, and reaching the end (all of the book read) marks it as `read`. Opening an `abandoned` one marks it as `reading` again, since reading on is taking it up, unless the user turned that off in their settings (`resume_abandoned_readings`, on by default), and then only the position is saved. Rereading never takes back that a book was read, and `abandoned` is only ever chosen;
- `PATCH /documents/{id}/reading` sets the status, the rating (from 1 to 10, in half stars of a five-star scale) and the visibility, and `clear` leaves the status or the rating without a value. It saves the reading on first use, so a book is marked to be read before it is opened;
- A reading is `private`, its reader's alone, or `public`. A new reading takes its user's default, private unless they change it. `GET /documents/{id}/readings` lists, by username, the public readings of other users of a `Document` the user sees, from accounts the user sees: their status, rating and progress, never where they stopped, the passage or when they read. The `reading.visibility` setting (see *System*) is `user_choice` by default, and `private` keeps every reading to its reader, while each reading keeps its choice for when the setting allows it again. The administrator gets no exception;
- An annotation is made with `POST /documents/{id}/annotations` on a `Document` the user sees. Its motivation is `highlighting`, for a passage, which it must quote, with or without a note of up to 10,000 characters in Markdown, or `bookmarking`, for a place to come back to, with an optional name. Its target holds the unit, an EPUB CFI (a range for a passage; none in a PDF), the passage and the text around it, and the fractions of the unit and of the whole book before it. What it marks never changes;
- An annotation is `private`, its user's alone, or `public`. A new highlight takes its user's default, private unless they change it, and a bookmark is always private: asking for a public one answers `422`. The `annotations.visibility` setting (see *System*) is `user_choice` by default; while it is `private`, no one sees another's annotations, a public one is refused with `422` and new ones are private whatever the user's default, so allowing it again shows only what was public before;
- `GET /documents/{id}/annotations` lists the user's own annotations and the public ones of accounts they see, as the book reads or the newest first (`sort`), filtered by unit, motivation and whose they are, a page at a time. `PATCH` changes the note or the visibility and `DELETE` deletes one: only who made it may, others who see it get `403`, and one the user does not see is `404`. The administrator gets no exception;
- A user gathers highlights in annotation collections, which the interface calls groups: "Spelling mistakes", "Well-turned phrases". They span every document, or, created with `document_id`, belong to one document alone and take only its highlights ("Characters" in a novel); which one never changes. They are always private: no one else, the administrator included, sees them, and another user who sees a public highlight is not told which collection it is in. Each has a name and an sRGB color in CSS hexadecimal notation, which its highlights take. The name is unique among the user's collections that span every document, and among those of each document, so a document's own collection may share a name with one of every document; the interface tells them apart. A document's own collection is hidden, like its highlights, while the user no longer sees the document, and stays, on its `RemovedDocument`, when the document is removed, taking no new highlight;
- A highlight goes in at most one collection, so it has one color: `collection_id` when it is made or changed, and `clear` with `collection` to take it out. A bookmark goes in none. A collection the user does not have, or one that belongs to another document alone, answers `422`;
- `GET` / `POST /users/me/annotation-collections` and `GET` / `PATCH` / `DELETE /users/me/annotation-collections/{id}` manage them. The listing goes by name or by the last one used (`sort`), filtered by name, by the document they have passages of and by the document a highlight is being made in (`usable_in`: those of every document and its own), a page at a time, each with the document it belongs to, if any, each with how many passages the user still sees. Deleting one keeps its highlights and their notes, in no collection;
- `GET /users/me/annotation-collections/{id}/annotations` lists a collection's passages from every document, the last one made first, each with its document. Those in documents the user no longer sees are left out, and come back if they see the document again. Those of a document removed from the library stay, with its title and authors instead of a link to it. `GET /documents/{id}/annotations` takes `collection_id` to show only those of some collections;
- Once an upload is cataloged, its `Manifestation` is looked up in the external metadata sources the `metadata.sources` setting lists (Open Library by default) in the background, once per `Manifestation`. The lookup sends only the ISBN, or the title and first author when there is none, and the answer only fills what is still empty: the subtitle, description, publication date, missing identifiers and publisher of the `Manifestation`, the language of its `Expression`, and the first publication date, description and authors of its `Work`. Without an ISBN only the `Work` is filled, since a search finds a work and not an edition. Nothing the file or a person set is ever overwritten;
- An agent's profile is what external sources know of them: identifiers in other authorities, a portrait, a biography and a quote, each in the languages of the interface. The sources are the `metadata.agent_sources` setting (Open Library, then Wikimedia, by default), each an adapter of one contract (`catalog.AgentSource`), so a source can be added or replaced without touching the rest. The first request for an agent's profile (`GET /agents/{id}/profile`) schedules its lookup, in the background and once per agent, and answers `pending`; the interface asks again until the profile is `found`, `not_found` or `off` (every source turned off). Only persons are looked up, since a collective agent's homonyms need more than years to tell apart;
- The lookup asks the sources in order. Each receives what the catalog knows (the agent's names, the years of their begin and end dates, their identifiers and the ISBNs of up to three editions of works they authored) plus the identifiers the sources before it found, and fills only what those left missing. Open Library identifies the author through an edition of their works, or by a search whose years match, and answers the author's identifiers alone: its record links to Wikidata, VIAF and ISNI, and its photos and biographies are left out, since it records no license for them. Wikimedia reads the Wikidata item those identifiers name, or else searches Wikidata and keeps the first human whose years match, or, with no year known, the first writer; from the item it takes a thumbnail of the portrait on Wikimedia Commons, the introduction of the Wikipedia article and the first of the agent's own quotes on Wikiquote, each with its credit and license;
- What the lookup finds is kept in lum's own model, so a profile never waits on the network or tells a source who reads what: the identifiers become the Agent's (`AgentIdentifier`, never replacing one of the same scheme it already has), and the texts (`AgentProfileText`) and the portrait (`AgentPortrait`, the image itself, sent by `GET /agents/{id}/portrait` with its digest as a strong ETag) hang from an `AgentProfile`, which also records that no source knew the agent. Every text and the portrait keep their creator, license, license address and source, which the interface shows with them, as CC BY-SA asks of Wikipedia and Wikiquote and Commons asks of its files. A biography a person or a file set on the Agent (`description`) is shown instead of the source's;

#### Standards

- [FRBR](https://repository.ifla.org/handle/20.500.14598/811) and [IFLA LRM](https://repository.ifla.org/handle/20.500.14598/40): `Work`, `Expression` and `Manifestation` are FRBR's, `Document` stands in for its Item, and `Agent` is LRM's;
- [RDA](https://www.rdatoolkit.org/) and [MARC 21](https://www.loc.gov/marc/bibliographic/) field 245: The title elements of a `Manifestation` (title, subtitle, part number and part name) and its edition statement (field 250);
- [EDTF](https://www.loc.gov/standards/datetime/) (ISO 8601-2): The publication date, which is often partial or uncertain;
- [IANA Media Types](https://www.iana.org/assignments/media-types/) (RFC 6838): How a file's format is identified and stored;
- [HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110) (RFC 9110): Range and conditional requests on downloads;
- [Readium Locator](https://readium.org/architecture/models/locators/) and [EPUB CFI](https://w3c.github.io/epub-specs/epub33/epubcfi/): How a reading's position is recorded;
- [W3C Web Annotation Data Model](https://www.w3.org/TR/annotation-model/): The motivations of an annotation, its body and target, the text quote that finds its passage, and the collections that gather them;
- [CommonMark](https://commonmark.org/) and [GitHub Flavored Markdown](https://github.github.com/gfm/): The syntax of the notes;
- [Content-Disposition](https://www.rfc-editor.org/rfc/rfc6266) (RFC 6266) and [RFC 8187](https://www.rfc-editor.org/rfc/rfc8187): The download's file name, in UTF-8 with an ASCII fallback;
- [EPUB 3](https://www.w3.org/TR/epub-33/) and [Dublin Core](https://www.dublincore.org/specifications/dublin-core/dcmi-terms/): The EPUB package metadata the extractor reads;
- [EPUB 3](https://www.w3.org/TR/epub-33/) and [EPUB Open Container Format](https://www.w3.org/TR/epub-33/#sec-ocf): The package (manifest, spine, navigation document, and the EPUB 2 NCX) the publication is read from, and font obfuscation;
- [CSS Cascade Layers](https://www.w3.org/TR/css-cascade-5/): The layer the publisher's styles are put in;
- [MARC Code List for Relators](https://www.loc.gov/marc/relators/): The contributor roles, as codes or terms; roles from other vocabularies count as missing;
- [ONIX code list 5](https://www.editeur.org/14/Code-Lists/): Identifier types some EPUBs declare for their ISBN or DOI.
- [Open Library](https://openlibrary.org/developers/api): The first external metadata source, and the first source of agents' identifiers;
- [Wikidata](https://www.wikidata.org/wiki/Wikidata:Data_access) (CC0), [Wikipedia](https://www.mediawiki.org/wiki/Extension:TextExtracts), [Wikiquote](https://www.mediawiki.org/wiki/API:Parsing_wikitext) and [Wikimedia Commons](https://www.mediawiki.org/wiki/API:Imageinfo): The sources of agents' profiles, asked as the [Wikimedia User-Agent policy](https://foundation.wikimedia.org/wiki/Policy:Wikimedia_Foundation_User-Agent_Policy) asks;
- [Creative Commons BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/): The license of Wikipedia's and Wikiquote's texts, credited with each;
- [VIAF](https://viaf.org/) and [ISNI](https://isni.org/) (ISO 27729): Identifiers of agents, kept with Wikidata's and Open Library's;

### Auth

The Auth domain is responsible for user accounts and for proving who a user is. It provides the following entities:

- `User`: The account, with a username, a real name and a bio;
- `User` also has a role: `admin`, who manages the instance's accounts, or `member`;
- `UserPassword`: The password credential of a `User`, which stores only the hash;
- `UserSettings`: The preferences of a `User`: the visibility new Documents get, whether they may be downloaded, whether other users see the account, the visibility new readings get, the visibility new highlights get, the visibility new shelves get, whether opening an abandoned book takes it up again, how many pages the reader fetches ahead and back, and the language of the interface (a BCP 47 tag, or none to leave it to each device);
- `ReaderProfile`: A named set of reader settings of a `User`, chosen on each device, holding only the settings it changes (see *Reader*). Two of one user's profiles never share a name, and deleting the user deletes them;
- `Invitation`: A link a `User` hands out so someone may create an account, with an optional label, expiry and limit of uses, the count of accounts it created and, once revoked, when. Each account records the invitation it came through.

#### Domain Rules

- A user registers with a username and a password, and may add a name, a bio and whether other users see the account;
- The first account of an instance becomes its administrator. After it, registration follows the `auth.registration` setting: `closed` by default, which answers `403` and leaves account creation to the administrator (`POST /users`); `admin_invitations`, which admits whoever holds an invitation link the administrator created; `invitations`, which admits whoever holds one any user created; or `open`, where anyone registers. The administrator creates accounts under every value;
- An invitation link admits someone while it is not revoked, has not expired, has uses left and the setting accepts links from its creator's role. The setting is read on every request, so a link it stops accepting is suspended at once, not deleted, and works again if the setting changes back;
- Creating a link follows the same rule: the administrator may under `admin_invitations`, any user under `invitations` and `open`, and nobody under `closed`. A link cannot be created already expired;
- A link's secret is 32 random bytes in base64url, shown once when the link is created. lum keeps only its SHA-256 digest, so the database alone never yields a working link. The interface puts the secret in the fragment of the address (`/register#invitation=…`), which browsers never send to a server, so it stays out of access logs;
- Registering through a link counts a use in the same transaction that creates the account, so a failed registration, such as one with a taken username, gives the use back. A link that admits no one answers `403` whatever the reason, so a guess learns nothing;
- Each client, named by its address without the port, may present 10 links that admit no one in 15 minutes, between the check and registration; after that both answer `429` with `Retry-After` until the window passes. Behind a reverse proxy every client shares the proxy's address, and so shares the count;
- A link's creator and the administrator may revoke it, which keeps it listed to its creator as revoked. Users see the links they created, whatever their status; the administrator sees every link that admits someone now. Deleting a user deletes their links, and the accounts those links created stay;
- An instance that already had accounts before roles existed makes its oldest account the administrator;
- The username is normalized before saving, so `Machado` and `machado` are the same account, and a taken username is rejected with `409`;
- The name is a single free-form field in natural order, with no given/family split. Extra spaces are trimmed and collapsed;
- A password must have between 15 and 256 characters, with no composition rules;
- Credentials live outside `User`, one entity per kind, so the hash is never loaded with the account. A `UserPassword` is deleted along with its `User`;
- Logging in returns a signed token. A wrong username and a wrong password get the same `401`, so the response never reveals which accounts exist;
- A token is signed with a secret of at least 32 bytes, names the user as its subject and expires after `LUM_JWT_TTL` (24 hours by default). Validation pins the signing algorithm and checks the issuer, the audience and the expiration;
- Every endpoint but the server description, registration, the invitation check and login requires the token as a bearer token in the `Authorization` header. A missing token, and one that is invalid, expired or names a deleted account, get `401` with a `WWW-Authenticate: Bearer` challenge, which carries `error="invalid_token"` in the second case;
- The account is loaded on every request, so a role change or a deleted account takes effect at once rather than when the token expires;
- Users always see their own account, and the administrator sees every one. Whether they see one another follows the `auth.user_visibility` setting: `public`, `private`, or `user_choice` (the default), where each account is private unless its user makes it public. An account the user may not see is `404`, as if it did not exist;
- A user without saved settings has every default: private Documents that may be downloaded, a private account, the reader fetching as far as the instance allows, and the interface in each device's language;
- The interface language is saved as a canonical BCP 47 tag, whatever form the user sends (`PT_br` becomes `pt-BR`), and an empty one leaves the choice to each device again; a tag that is not BCP 47 answers `422`. lum keeps any well-formed tag, and the interface speaks the closest language it has, the same tag or one of the same language;
- How far the reader fetches is the user's choice, bounded by the instance's `reader.fetch_ahead` and `reader.fetch_behind`: the settings answer the smaller of the two, while the choice stays saved as the user made it, so lowering the limit never takes it away. A user cannot choose more than the limit in force: such a change answers `422`, and nothing in it is saved. The limit itself has no upper bound, which is the instance owner's to decide.

#### Standards

- [PRECIS](https://www.rfc-editor.org/rfc/rfc8264) (RFC 8264): The username follows the UsernameCaseMapped profile (RFC 8265), and the name follows the Nickname profile (RFC 8266);
- [W3C Personal names around the world](https://www.w3.org/International/questions/qa-personal-names): Why the name is a single field;
- [NIST SP 800-63B](https://pages.nist.gov/800-63-4/sp800-63b.html): The password length policy;
- [JWT](https://www.rfc-editor.org/rfc/rfc7519) (RFC 7519), signed with HS256 (RFC 7518) and following the JWT best practices (RFC 8725);
- [Bearer Token Usage](https://www.rfc-editor.org/rfc/rfc6750) (RFC 6750): How the token is sent, and the challenge of a `401`;
- [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585): `429 Too Many Requests`, sent with `Retry-After` (RFC 9110, section 10.2.3);
- [Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457) (RFC 9457): Every error response.

### Hashing

The Hashing domain is responsible for turning passwords into hashes that are safe to store, and for checking a password against them.

#### Domain Rules

- Passwords are hashed with Argon2id, using the OWASP minimum parameters (19 MiB of memory, 2 passes, 1 lane), a random 16-byte salt and a 32-byte key;
- The hash is stored as a single string that carries its own parameters, so they can be raised later without invalidating existing hashes;
- Passwords are normalized before hashing, so a composed and a decomposed accent give the same hash;
- Checking a password uses the parameters stored in its hash, and the comparison takes constant time;
- Hashing happens in the API layer, never in an Ent hook, so Ent never sees the plain password.

#### Standards

- [Argon2](https://www.rfc-editor.org/rfc/rfc9106) (RFC 9106): The hashing function;
- [PHC string format](https://github.com/P-H-C/phc-string-format/blob/master/phc-sf-spec.md): How the hash and its parameters are stored (`$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>`);
- [OWASP Password Storage Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html): The minimum parameters;
- [PRECIS](https://www.rfc-editor.org/rfc/rfc8265) OpaqueString profile (RFC 8265): The password normalization.

### Shelves

The Shelves domain is responsible for the groups of Documents users put together. It provides the following entities:

- `Shelf`: A named group of Documents, with an optional description, owned by a `User`, or by the instance when it has no owner;
- `ShelfEntry`: A `Document` on a `Shelf`, recording when it was put there. A `Document` may be on any number of shelves, and a shelf holds any number of Documents.

#### Domain Rules

- A user's shelf is `private` (its owner alone) or `public` (every user who sees the owner's account). A shelf that does not choose takes the owner's `default_shelf_visibility`, `private` until they change it;
- The instance's shelves are created and kept by the administrator alone, and every user sees them. They are always public;
- Each user sees on a shelf only the Documents they see, so a public shelf never reveals another user's private Documents, and its count of Documents is the viewer's;
- Only a shelf's owner changes it, renames it, deletes it or puts Documents on it, and only the administrator for the instance's; others who see it get `403`, and a shelf a user does not see is `404`;
- A user puts on a shelf only a `Document` they see. Putting one that is already there changes nothing, and taking one off, or deleting the shelf, leaves the `Document` in the library;
- Deleting a user deletes their shelves, and deleting a `Document` takes it off every shelf;
- Shelves are listed with the instance's first, then the user's own, then the others', each by name. `GET /shelves` lists them a page at a time, searched by name (`q`) and filtered by owner (`owner_id`, or `owner` for the user's own or the others'), by whether they are the instance's (`instance`), by whether the user may change them (`editable`), by a `Document` they hold (`document_id`) and by their ids (`id`), and `GET /documents?shelf_id=` lists a shelf's Documents. Asking for a `Document` and the ids of the shelves a screen shows tells which of them hold it, without listing every shelf that does.

### Identifiers

The Identifiers domain is responsible for the identifiers of a `Manifestation`. It provides the following entity:

- `ManifestationIdentifier`: One identifier of a `Manifestation`, made of a scheme (ISBN, ISSN, DOI…) and a value.

#### Domain Rules

- The accepted schemes are a fixed list: the standard ones (`isbn`, `issn`, `doi`, `lccn`, `oclc`) and provider-specific ones (`asin`, `google_books`, `open_library`, `goodreads`);
- The same scheme and value can only exist once, and an identifier is deleted along with its `Manifestation`;
- An ISBN can be written as ISBN-10 or ISBN-13, with or without hyphens and spaces. Its check digit is validated, and it is always stored as ISBN-13 digits without hyphens, so the same ISBN typed differently is caught as a duplicate;
- An ISSN has its check digit validated and is stored as `NNNN-NNNC`;
- Values of the other schemes are stored as given;
- Scheme and value cannot change: fixing a typo means replacing the identifier;
- Normalization only runs when an identifier is written, so queries must normalize their input the same way before searching. The rules live in `internal/domain/identifiers` so both can use them.

#### Standards

- [ISBN](https://www.isbn-international.org/) (ISO 2108): Identifies a `Manifestation`, never a work, and each format of an edition gets its own;
- [GTIN / EAN-13](https://www.gs1.org/standards/barcodes/ean-upc) (GS1): An ISBN-13 is an EAN-13 with prefix 978 or 979, and shares its check digit;
- [ISSN](https://www.issn.org/) (ISO 3297): Identifies serials;
- [DOI](https://www.doi.org/) (ISO 26324): Persistent identifier, mostly for scholarly books and chapters;
- [LCCN](https://www.loc.gov/marc/lccn.html) and [OCLC](https://www.oclc.org/) numbers: Library catalog identifiers.

### Reader

A first reader is implemented for EPUB and PDF: the API side (see *Documents*) and, in the interface, the plain presentation with pages and scrolling, the table of contents, the position and progress always shown, the position saved on the server and resumed on any device, the reading's status, rating and visibility, and reader profiles saved on the server and chosen per device, holding for now the way to move through the book, what the mouse wheel does, the size of the text and the height of its lines, how far the reader fetches ahead and which popups show (`GET`, `POST`, `PATCH` and `DELETE` under `/users/me/reader-profiles`). The other typographic settings and the skeuomorphic modes are not yet. This section records what has been decided and the research behind it, which guides every layout decision. Where the research and a design wish disagree, the research wins, unless the choice is left to the reader as an option.

#### Decisions

- One reader for every format (EPUB, PDF, plain text, Markdown…). Each format is an adapter behind a common contract, and supporting a new format means writing its adapter, never a second reader;
- The reader loads a book in parts as the reader advances, through paginated API requests, and never needs the whole file;
- The API pages through content units, never through screen pages: a PDF page, an EPUB spine item, a Markdown or plain text section. The interface lays the units out into screen pages according to the reader's profile, since how many pages a reflowable book has depends on the typeface, the size, the spacing and the screen, which the server does not know. A fixed layout such as a PDF page is shown as it is;
- The contract between the API and the reader is lum's own publication (`GET /documents/{id}/publication`), not the Readium Web Publication Manifest: the reader needs what that manifest lacks (each unit's length in characters, image sizes, which resources to load at once), and its open extension fields would reach the typed client untyped. Other reading apps get the original file through OPDS instead; the publication is the shape lum's own reader needs;
- The reader is lum's own, not Readium's navigator: the reader's distinctive parts (the 3D book and scroll, the reading tests, annotations handled from the text itself) need control over how pages are laid out and how the text answers the reader, and Readium's navigator also runs a book's scripts with the page's origin;
- A PDF's pages are drawn in the frame by PDF.js, with the text laid invisibly over each page so it can be selected and searched, rather than drawn into images on the server, which would need a renderer linked through CGO and would lose the text. Every page of the book is laid out at once at its size, so the pages never move when one arrives; pages are fetched as they come close to the screen, within the reader's fetch limits, and drawn only within a screen of it, since a drawn page holds far more memory than its file. When turning pages, each page shows whole, alone or beside others; when scrolling, it fits the screen's width, though never past 125% of its size, as PDF.js's own automatic zoom does, so a wide screen does not blow a small page up. A frame of an opaque origin may run no module from another origin and start no worker, so the interface bundles PDF.js and hands it to the frame as blobs, with the image decoders, fonts and CMaps it asks for; PDF.js parses in the frame's own thread, which runs apart from the interface's page. The frame of a fixed-layout book therefore lets its own blobs and WebAssembly run, which nothing of a book can use, since the API removes every script and the frame creates no script element;
- The browser never loads anything from a book by URL. The interface fetches every unit and resource with the user's token, like any other request, and hands them to the frame that shows the book, which is sandboxed without `allow-same-origin`, so a book can never reach the session even if a script slipped through the API's cleaning. No credential ever travels in a URL;
- Images load as they come close to the screen, asked for by the frame that shows them, while stylesheets and fonts load with their unit, since the text cannot be laid out without them. The API gives every image its size, so its place is reserved and the pages never move when it arrives;
- The reader fetches ahead of the reader, by default up to 10 pages forward and 5 back (a page is a screen's height when scrolling), crossing into the next unit when needed. The administrator sets the limit and each user may fetch less, never more. A user's choice is kept as they made it when the administrator lowers the limit: the reader uses the smaller of the two, so raising the limit again gives the user back their choice;
- The publisher's styles stay below the reader's settings through a CSS cascade layer, which the API wraps them in without their `!important`, so the reader's settings always win without the selector specificity fights Readium CSS is made of. Whether a book keeps its publisher's styles at all is a reader setting;
- Three ways to move through a book, each a reader setting: pages turned one at a time, continuous scrolling, and a skeuomorphic 3D scroll (a parchment the reader literally unrolls);
- Pages turn with the keys, a click or tap near either side of the screen, a swipe, and the mouse wheel or a touchpad, as calibre's paged mode does: a wheel that reports lines or pages turns a page with each event, at once, while one that reports pixels (a touchpad, or a wheel the browser smooths) turns a page each time its movement passes 60 pixels, a sum that starts over after a second without movement or when the direction changes. Wheel movement is in CSS pixels, so the threshold holds on any screen. Turning the wheel down turns to the next page, as it moves down a scrolling document; the profile can turn it around, or keep the wheel from turning pages at all. When scrolling, rolling past the end of a chapter opens the next one, and past its start the previous one, once the reader has rested at that edge for half a second, as calibre's flow mode does, so the rest of a strong roll never skips the end of a chapter;
- Two presentations: a plain one, which only shows the text, and a skeuomorphic one, which shows a 3D book sized after the physical edition, so a larger book looks larger. The skeuomorphic modes come later;
- Every typographic choice is a reader setting: typeface (dyslexia typefaces included), size, line height, letter and word spacing, paragraph spacing, line length, margins, alignment, hyphenation and colors. The more settings, the better;
- The size is a percentage of the default, which is itself relative to the browser's, and the line height a multiple of the size. Neither has an upper limit; the size is at least 1% and the line height at least 1, below which lines overlap. The size reaches text the publisher gave an absolute size too (pixels, points, `medium`…): the frame turns each into the same share of the reader's size as it was of the browser's usual 16 pixels. Larger text widens the column, so a line keeps its characters where the screen has room, and leaves the margins as they are. A PDF, whose pages are fixed, ignores both. The profile form shows them on a sample as they change;
- When the text is laid out again, by a new setting or a new window size, the reader returns to the place the user last moved to, not to what the new layout happens to show, so growing the text and shrinking it back never drifts;
- Reader settings are saved on the server and grouped in profiles the user names and switches between (a large monitor, a phone, a laptop…);
- A profile holds everything that depends on where and how one reads: the typographic settings, the colors and theme, the way to move through the book (pages, scrolling or the 3D scroll) and the presentation (plain or the 3D book). What belongs to the book rather than the device (the reading position, bookmarks and annotations) is outside profiles, tied to the Document and the same on every device;
- The typefaces are the system's serif and sans serif, three lum brings under the SIL Open Font License (Literata, made for digital books; Atkinson Hyperlegible, for low vision; OpenDyslexic) and the book's own. The interface loads the files of a typeface only when a profile uses it, from lum itself, and hands them to the frame, which can fetch nothing;
- The space between letters, between words and after paragraphs is a multiple of the size of the text, and 0 leaves what the book chose. A line's length counts the space added between letters, so it holds the same number of characters. Margins are in CSS pixels, the side one on each side of every column; none of these has an upper limit, but the reader leaves the text most of the screen whatever the margins;
- Text the book justifies or aligns at the left follows the reader's alignment, while what it centers or aligns at the right, such as a title or a signature, stays there. Justified text is always hyphenated, and text aligned at its start only when the reader asks;
- The colors are a palette: paper, white, sepia, night, or custom, whose two colors the user picks, with a warning, never a refusal, when their contrast is under the 4.5:1 of WCAG 2.2. The night and custom palettes replace the colors a book gives its text, chosen for a light page, and on a dark page images keep a white background, since many are black on nothing. The reader's header, footer and notes take the palette too, and a PDF only the color around its pages;
- A page of a reflowable book shows up to four columns of text, two by default, as an open book does. The number is a maximum, because the size of the text comes first: a column narrower than 40 characters, its gap aside, disrupts reading, so a narrow screen or larger text shows fewer columns, and the profile keeps the number chosen for a wider one. The form says when this screen shows fewer. Turning a page turns every column at once. Scrolling always has one column;
- The same setting is how many pages of a fixed layout such as a PDF show side by side when turning pages, and every one of them turns at once. A page's text shrinks with it, so pages shrink to no less than 75% of their size to make room for another, and fewer show where they would; a page the screen's height already makes smaller than that shrinks no further. The size compared is the book's page of middling width, so the number stays the same from cover to cover. Pages are grouped from the first: with two, 1 and 2, then 3 and 4. The place saved is the first page on screen, while progress counts to the end of the last, so the book ends when its last page shows;
- Every profile starts from the System Default, fixed values taken from the research below: lines of at most 60 characters, centered with margins on wide screens; line height 1.5; text aligned to the left, not justified; dark text on a slightly warm, light background; a size relative to the browser's default, so a reader who enlarged the system's text starts larger; pages of two columns, in the plain presentation, the wheel turning down to the next page; every popup shown; and the system's serif typeface, until a reading test recommends another. The System Default is never offered as a profile to read with, since one device needs pages and another scrolling; users reach it by restoring a setting or a whole profile;
- A profile keeps only the settings it changes, over the System Default, as Readium's reading preferences and Windows Terminal's profiles do: restoring a setting is forgetting it, the interface marks what a profile changed, and a better default reaches every profile that left it alone. How far the reader fetches works the same way, over the user's own setting, and never beyond the instance's limit;
- Pointing at a link previews where it leads in a popup, as Wikipedia's page previews do, so the reader never leaves the page to read a note: a footnote shows whole, up to 600 characters and an ellipsis; a link to another part of the book shows its heading and how the passage begins; a link outside the book shows the site it opens. Each popup opens with an icon and a word for its kind (a note, a passage of the book, a site, an email address or a phone number), so it is clear where it comes from, and a link to an email address or a phone number says it opens the user's email program or phone app, not a new tab. Popups lock as Crusader Kings III's tooltips do: a bar fills for a second and a half while the pointer stays on the link, then the popup stays while the pointer is on it, and a link inside it opens a popup of its own, which locks in turn; an unlocked popup closes when the pointer leaves its link, and leaving a popup for its parent closes it. Each kind is a profile setting, all on by default. A note is what the book marks as one (EPUB 3 `noteref` and `footnote`, `endnote` or `rearnote`, or DPUB-ARIA `doc-noteref`, `doc-footnote` and `doc-endnote`), or else a link whose text is a short marker (a number, an asterisk, a dagger, a roman numeral) raised above the line or linked back to from its target, which is how most unmarked books write them; anything else is a link, so a wrong guess shows a passage, never a broken note. The popup is drawn by the interface over the frame, since the 3D book will leave no room for it inside the page, and the frame sends it the text as a tree of text and emphasis, never markup, so nothing in a book reaches the interface's page; the same component opens over a selected passage and over a highlight, and will show the passages the forum cites;
- Following a link or an entry of the contents keeps the place it leaves in the browser's history, so the back button returns to it, as a finger kept between the pages of a printed book would; turning pages does not add to the history, and leaving the reader leaves every such place behind;
- Each device remembers, locally, which profile the user chose on it; the server never guesses it, since screen sizes alone do not tell a tablet from a small laptop. A device with no profile chosen asks for one the first time a book opens there, in a dialog over the reader rather than a page of its own, even when the user has none yet: it then goes straight to creating one, in a simple form (a name, and pages or scrolling, each drawn as it looks) or an advanced one (every setting), whose name starts as "Default settings" in the interface's language. A device whose profile was deleted asks again, and switching profiles is always one step away inside the reader.
- The reader saves the place shown once the user rests on it for two seconds, and when the page is hidden or left, so turning pages saves once. A place is anchored in the text: the frame finds the first character on screen and records its EPUB CFI from the unit's root, with an element's id asserted where it has one, and the 100 characters that start there, and finds it again by the CFI, else by the passage, else by the share of the unit, since another screen breaks pages elsewhere and an edited book shifts its elements. The book opens at the place in the address, so a reload or the back button returns to it, else at the saved one. When another device saved a place since, at another unit or more than a hundredth of the book away, a banner offers it ("Go there" or "Stay here") and saving waits until the user answers or turns the page; the reader checks on opening at an addressed place and whenever the page comes back into view. The end of the book is the end of its last unit in reading order; reaching it marks the book as read, and a notice says so, offers the rating and undoes it, after which the end no longer marks it until the reader leaves it;
- The reading's status, rating (five stars with halves) and visibility are chosen from a panel in the reader's header and on the document screen, each change saved at once; choosing the status already chosen takes it back, and the visibility only shows while the instance lets users show readings. The document screen also opens the reader with how much was read, shows when, and lists the readings of other readers, and the list of documents shows each one's status, progress and rating;
- Selecting a passage offers to highlight it or to write a note on it, in an EPUB or a PDF; clicking a highlight opens it to change or delete. Highlights are painted with the CSS Custom Highlight API, which colors text without adding elements to the book, since an element would shift what every EPUB CFI counts. A passage is found again by its CFI while the text there still reads the same, else by its quote, choosing among equal passages the one whose surroundings match best. A passage belongs to one unit, so a selection that runs into a PDF's next page keeps its part on the first;
- Highlights may overlap, a part of another or the very same passage any number of times, each with its own group, note and visibility. The text takes the color of the one on top, the shortest, else the last one made: mixing their colors would show one that is none of theirs and darken the background under the text. Each highlight that overlaps another is also underlined in its own color from its start to its end, on up to three lines. Clicking where several overlap lists them, and pointing at one makes its passage stand out. An open form with nothing changed gives way to a new selection, so a part of a highlight can be selected right after clicking it, and a highlight's form offers to highlight its passage again;
- A note shows beside the page, level with its passage, drawn by the interface so nothing a user wrote enters the book's document. Notes that would overlap move down, and pointing at one makes its passage stand out. With several columns, or pages of a PDF side by side, the notes of the first go in the left margin and those of the last in the right one, as in a printed book, while those between are icons in the gap beside their column. When a page of one column leaves too little room on its right but enough on both sides together, it moves left while there are notes; where there is no room at all, as on a phone, each note is an icon at the edge of the page that opens it;
- Notes are written in Markdown and drawn from its syntax tree, never as HTML, since another user may have written them: HTML shows as text, only web and email links work, and an image is only linked, so reading a note tells no other site;
- The ribbon in the header bookmarks the page shown, and takes the bookmark off a page that has one. A panel lists the user's highlights, their bookmarks and other readers' public annotations, each with its passage and place, in the order of the book, and opens the book there as a jump, which the back button undoes;
- Selecting a passage offers the user's groups of every book and the book's own, marked with a book, the last used first and searched on the server when there are more than fit, so highlighting in one takes a single click; a new group is created right there, for every book unless the user turns on "Only in this book". The screens of groups name the book a group belongs to. A group's highlights take its color, translucent, and those in none stay yellow. The panel filters the highlights by the groups with passages in the book;
- The screen of a group opens each passage in its book by its unit, progression and CFI, kept in the address (`cfi`), so it opens in a new tab too. When the user had stopped elsewhere, the reader says where and offers to go there, and does not save the new place until they answer or move on;
- Other readers' annotations are drawn on the page only on devices where the user turns that on, off by default, since a stranger's note interrupts reading and may tell what comes next. The page then shows the latest 100 near the place read, and the panel all of them;

#### Research

- **Personal settings beat any default.** In a study of 352 adults reading 16 common typefaces, each reader read about 35% faster in their fastest typeface than in their slowest, and the fastest one differed between readers. Readers' preferred typeface was not their fastest: they read 14% faster in their fastest one, though 73% believed their preferred one would be fastest ([Wallace et al., 2022](https://jeffhuang.com/papers/Readability_TOCHI22.pdf), Readability Consortium). Settings are therefore per reader, and a typeface recommendation can come from measuring the reader's speed rather than asking;
- **Line length around 55 characters.** On screen, 55 characters per line gave the best comprehension and was read faster than short lines; very short (25) and very long lines disrupt eye movements ([Dyson & Haselgrove, 2001](https://www.semanticscholar.org/paper/The-influence-of-reading-speed-and-line-length-on-Dyson-Haselgrove/602a53a86c84dcdf8b5024c3a2abd2950389b55a); [Nanavati & Bias, 2005](https://journals.uc.edu/index.php/vl/article/view/5765)). Line length is set in characters, not pixels;
- **Size depends on viewing distance.** Reading speed stays at its maximum over a tenfold range of sizes above a critical print size of about 0.2° of x-height, and falls sharply below it ([Legge & Bigelow, 2011](https://graphicdesign-research.com/images/LeggeBiglow-2011.pdf)). The same book needs different sizes on a phone and on a monitor, which is what profiles are for. Older readers read and prefer larger sizes ([Bernard, Liao & Mills, 2001](https://www.researchgate.net/publication/228981600_MM_The_Effects_of_Font_Type_and_Size_on_the_Legibility_and_Reading_Time_of_Online_Text_by_Older_Adults));
- **For dyslexia, spacing matters more than letterforms.** Extra letter spacing made dyslexic children read faster and more accurately ([Zorzi et al., 2012](https://doi.org/10.1073/pnas.1205566109), PNAS), while OpenDyslexic brought no gain in speed or accuracy ([Wery & Diliberto, 2017](https://www.ncbi.nlm.nih.gov/pmc/articles/PMC5629233/)). Dyslexia typefaces are offered, since some readers prefer them, but letter and word spacing are the settings that help;
- **Knowing where one is in the book helps memory.** Readers on a Kindle placed the events of a story in order worse than readers of a paperback, which the authors attribute to the missing physical sense of progress through the book ([Mangen, Olivier & Velay, 2019](https://www.frontiersin.org/journals/psychology/articles/10.3389/fpsyg.2019.00038/full)). The reader always shows where the reader is and how much is left; the 3D book's thickness serves that too;
- **Scrolling and paging.** Studies where readers had to scroll showed a larger advantage of paper over screens than those where they did not ([Delgado et al., 2018](https://www.uv.es/lasalgon/papers/Delgado%202018%20dont%20throw%20away%20your%20printed%20books.pdf)), though the difference between the two was not conclusive, and one study found scrolling on a tablet more pleasant than paging ([2022](https://link.springer.com/article/10.1007/s11145-022-10328-9)). Both are offered;
- **Colors.** Dark text on a light background is read and proofread better than the reverse ([Piepenbrock et al., 2013](https://www.researchgate.net/publication/236662424_Positive_display_polarity_is_advantageous_for_both_younger_and_older_adults)). Warm backgrounds (peach, orange, yellow) gave better reading than blue, blue-grey and green, for readers with and without dyslexia ([Rello & Bigham, 2017](https://www.cs.cmu.edu/~jbigham/pubs/pdfs/2017/colors.pdf)). Bright screens in the evening suppress melatonin and delay sleep compared with a printed book ([Chang et al., 2015](https://pubmed.ncbi.nlm.nih.gov/25535358/), PNAS), so a dim, warm night theme belongs among the color settings;
- **Justified text needs hyphenation.** Justified text without hyphenation leaves uneven gaps between words, which hinder some readers, notably dyslexic ones; WCAG's success criterion 1.4.8 (AAA) asks for text that is not justified. Alignment is a setting, and justified text is always hyphenated;
- **Tests set settings better than guesses.** The MNREAD chart measures, with sentences of decreasing size, a reader's maximum reading speed and the smallest size read at that speed ([Legge & Bigelow, 2011](https://graphicdesign-research.com/images/LeggeBiglow-2011.pdf)). Together with the typeface study above, it is the basis for measuring the reader instead of asking;
- **Faster reading costs comprehension.** Speed reading techniques, word-at-a-time presentation included, always trade comprehension for speed ([Rayner et al., 2016](https://doi.org/10.1177/1529100615623267)). lum offers none; its speed gains come from settings fitted to the reader;
- **Recalling fixes memory better than rereading.** Trying to recall what was read retains more than reading it again ([Roediger & Karpicke, 2006](https://doi.org/10.1111/j.1467-9280.2006.01693.x)), and reviews spread over growing intervals retain more than massed ones. That is the basis for the recall prompts and the spaced review of highlights;
- **No reading gimmicks.** Bionic Reading (bold word beginnings) has no effect on reading speed ([Acta Psychologica, 2024](https://pubmed.ncbi.nlm.nih.gov/38723450/)) and is not offered.

#### Standards

- [WCAG 2.2](https://www.w3.org/TR/WCAG22/) success criterion [1.4.12 Text Spacing](https://www.w3.org/WAI/WCAG22/Understanding/text-spacing): The layout survives line height 1.5, paragraph spacing 2, letter spacing 0.12 and word spacing 0.16 times the font size, without losing content;
- [Accessibility Requirements for People with Low Vision](https://www.w3.org/TR/low-vision-needs) (W3C): The text properties a reader must be able to customize (size, typeface, colors, spacing, line length, justification, margins);
- [Readium CSS](https://readium.org/readium-css/docs/CSS14-user_settings_recs.html): The user settings an EPUB reading system offers, as a reference for which settings to have;
- [CSS Custom Highlight API](https://www.w3.org/TR/css-highlight-api-1/): How highlights are painted without changing the book;
- [CSS Cascade Layers](https://www.w3.org/TR/css-cascade-5/) (CSS Cascading and Inheritance Level 5): How the publisher's styles stay below the reader's settings.

## Accessibility

Accessibility is planned, and little of it is built yet: the reader's frame carries the book's title, upload messages are announced, and the reader's typographic settings already serve readers with low vision (see *Reader*). Like the Reader section, this section records the decisions ahead of the implementation, because every screen and component is built against them. Its items are in the *Accessibility* part of the roadmap, in the order they are to be done.

### Target

- The whole interface, the reader included, meets [WCAG 2.2](https://www.w3.org/TR/WCAG22/) at level AA, which is also the international standard ISO/IEC 40500:2025. lum's own parts may never fall below it; a book can, since lum does not rewrite books, so for a book lum's duty is never to take away what the book provides and to tell the user what that is;
- A few level AAA criteria are part of the target, because they cost little and serve readers directly: [2.1.3 Keyboard (No Exception)](https://www.w3.org/WAI/WCAG22/Understanding/keyboard-no-exception), [2.3.3 Animation from Interactions](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions), [2.4.13 Focus Appearance](https://www.w3.org/WAI/WCAG22/Understanding/focus-appearance) and [1.4.8 Visual Presentation](https://www.w3.org/WAI/WCAG22/Understanding/visual-presentation), which the reader's settings already cover;
- [WCAG 3](https://www.w3.org/WAI/WCAG3) is followed but not targeted: it is still a working draft, and W3C itself advises meeting WCAG 2.2 meanwhile. The target is revised once WCAG 3 becomes a Recommendation;
- The same target satisfies the technical standards behind the laws that may reach an instance (see *Legal context*): EN 301 549 V4.1.1 requires WCAG 2.2 AA for the web, and ABNT NBR 17225 draws on the same guidelines.

### Priorities

The work is done in this order, so the earliest steps protect everything built after them:

1. **Foundations and checks in CI**: landmarks, names, focus, contrast and live regions on every screen, and automated checks that fail a pull request, so no new screen regresses;
2. **Keyboard**: every action reachable without a pointer, then shortcuts on top;
3. **Themes and motion**: before the skeuomorphic theme and the festive themes ship, since they are where motion, depth and color can break the target;
4. **Screen readers in the reader**: the reading position, annotations and previews with assistive technology;
5. **The books' own accessibility**: reading, showing and filtering by each book's accessibility metadata.

### Semantics and components

- Native HTML elements come first (`button`, `a`, `dialog`, `nav`, `main`, headings, lists), and ARIA only where no element does the job. A `div` with a click handler is never a control;
- Every screen has the landmarks `header`, `nav` and `main`, one `h1` naming what it shows, a `<title>` that says the same, and a "Skip to content" link as its first focusable element; the reader adds "Skip to the book";
- After a client-side navigation, focus moves to the new screen's `h1`, which a screen reader then reads, since a single-page application loads no new page for it to announce;
- shadcn-svelte's components rest on [Bits UI](https://bits-ui.com/docs/introduction), which claims WAI-ARIA compliance and keyboard navigation by default; each one lum adds is still checked against its pattern in the [ARIA Authoring Practices Guide](https://www.w3.org/WAI/ARIA/apg/) (APG). lum's own composite components follow an APG pattern by name, with its keyboard behavior: the documents grid and the shelves are a [Grid](https://www.w3.org/WAI/ARIA/apg/patterns/grid/), the rating stars a [Radio Group](https://www.w3.org/WAI/ARIA/apg/patterns/radio/), the searched choices of authors, shelves and groups a [Combobox](https://www.w3.org/WAI/ARIA/apg/patterns/combobox/), the contents and annotation panels a [Dialog](https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/) when they cover the book, and the link previews a non-modal dialog. A component that fits no pattern says so in its file;
- Composite widgets use a roving `tabindex`: one tab stop for the whole widget and the arrow keys within it, as the APG recommends, so the browser scrolls the focused item into view;
- Focus is never lost: closing a dialog, a popup or a panel returns it to the control that opened it, and deleting an item moves it to the next one, or to the list;
- Focus is always visible: an outline at least 2 CSS pixels thick, contrasting 3:1 with the colors around it, never replaced by a change of shadow, and never hidden under a sticky header, a popup or the 3D book (WCAG 2.4.7, 2.4.11 and 2.4.13);
- Status messages (an upload's progress, saving, "marked as read", an error) go to one polite live region in the root layout, and errors that stop the user to an assertive one, so they are announced without moving focus (WCAG 4.1.3). A form error is tied to its field with `aria-describedby` and `aria-invalid`, and focus goes to the first field in error;
- Every name a screen reader reads is a Paraglide message, translated like any text, `aria-label` included, and the interface's root carries the locale in `lang`. Decorative icons are hidden with `aria-hidden`, and a button with only an icon has a name;
- Targets are at least 24 by 24 CSS pixels (WCAG 2.5.8), and 44 on touch screens. Every action done by dragging has another way that is not (WCAG 2.5.7), as uploading has its button beside the drop area;
- Sign-in lets the user paste and lets password managers fill the form, and asks no cognitive test (WCAG 3.3.8).

### Keyboard

- Everything is usable with the keyboard alone, in a logical order and with no trap. A dialog the user cannot dismiss, such as the profile chooser, still offers a way out (back to the document), so the keyboard is never caught in it;
- Shortcuts are an extra on top of controls, never the only way to an action, as the APG asks. Every action with a shortcut also has a control, which declares the shortcut in `aria-keyshortcuts` and shows it in its tooltip, and `?` opens a cheat sheet of every shortcut on the screen;
- Shortcuts avoid the keys the APG reserves for the system and assistive technology: Caps Lock, Insert and Scroll Lock with any other key, Control with Option on macOS, the Meta key with any key, Alt with a function key, and any modifier with Tab, Enter, Space or Escape. They also leave the browser's own shortcuts alone (the address bar, reload, find, bookmarks, history, zoom, copy and paste);
- Shortcuts of a single character (letters, digits, punctuation) follow WCAG 2.1.4: a user setting turns them all off, and each can be remapped. They are on by default. In browse mode, NVDA and JAWS take single letters for their own navigation, so those shortcuts reach lum only in focus mode, which is one more reason every action has a control;
- Shortcuts are a user setting, kept on the server like the others, and the remapping is per user, not per device;
- The book's frame has its own focus, so a key pressed while it is focused never reaches the page. The frame passes every key it does not use on to the page through `postMessage`, and the page treats it as if it had been pressed there, so shortcuts work wherever focus is;
- The default map, to be confirmed by the user before it is built:

| Where | Keys | Action |
|---|---|---|
| Everywhere | `?` | Cheat sheet of shortcuts |
| Everywhere | `/` | Search the documents |
| Everywhere | `g` then `d`, `s`, `a`, `u` | Go to documents, shelves, annotation groups, user settings |
| Documents | arrow keys, `Home`, `End` | Move through the grid |
| Documents | `Enter`, `r` | Open the document, read it |
| Reader | `→`, `Page Down`, `Space` | Next page |
| Reader | `←`, `Page Up`, `Shift`+`Space` | Previous page |
| Reader | `]`, `[` | Next, previous chapter |
| Reader | `t` | Contents |
| Reader | `a` | Annotations panel |
| Reader | `b` | Bookmark the page, or take the bookmark off |
| Reader | `h`, `n` | Highlight the selection, write a note on it |
| Reader | `j`, `k` | Next, previous annotation |
| Reader | `p` | Reader profiles |
| Reader | `Escape` | Close the open popup or panel, else leave the book's focus |

### The reader with assistive technology

- The frame keeps its `title`, the book's title, so a screen reader names it. Each unit keeps its `lang` and `dir`, and the frame sets them from the publication when the unit has none;
- The API's cleaning only removes what it lists, so everything a book does for accessibility reaches the frame: headings, lists, tables, `alt`, MathML, `role`, `aria-*` and `epub:type`. Tests hold that, so a later cleaning cannot strip it silently. Where a book marks its structure with `epub:type` only, the frame adds the matching [DPUB-ARIA](https://www.w3.org/TR/dpub-aria/) role, since screen readers read roles and ignore `epub:type`;
- A screen reader moves through its own copy of the page, apart from what is on screen, which is why Thorium learns where the user is only from focus and clicks ([Thorium](https://thorium.edrlab.org/en/docs/300_accessibility/310_screenreaders/)). Paged mode lays every page of a unit side by side in columns, so a screen reader reads on past the page shown. The frame therefore follows focus and the selection: when either moves to text off the screen, it turns to the page that holds it, and the reading position is saved from it, so the place shown and saved is the place read;
- Turning a page announces it ("Page 12 of 340, chapter 3") in the page's live region, as a profile setting, on by default, since a live region says nothing to a reader without a screen reader. lum never tries to detect assistive technology, which would tell a site about a disability;
- Highlights are painted with the CSS Custom Highlight API, which adds no element to the book (see *Reader*). Browsers are only starting to expose such highlights to screen readers: in March 2026 Chromium exposed custom highlights on Windows and macOS but not on Linux ([CSSWG issue 6498](https://github.com/w3c/csswg-drafts/issues/6498)). lum does not rely on it: reaching a highlighted passage announces it, with its group, through the live region, `j` and `k` move between annotations, and the annotations panel lists them all with their passages;
- Notes beside the page are reachable by keyboard in the order of their passages, each a button named by the start of its passage, and a selection made with the keyboard (caret browsing, or `Shift` and the arrow keys) can be highlighted like one made with the mouse;
- Link previews follow WCAG 1.4.13: a preview also opens when its link takes keyboard focus, `Escape` closes it without moving focus, a key locks it at once instead of waiting a second and a half, and it stays while the pointer is over it;
- A PDF is read through the text layer PDF.js lays over each page; a scanned PDF without text has nothing a screen reader can read, and the document screen says so;
- Read-aloud follows EPUB Media Overlays where the book has them (see the roadmap's Reader part), as the European Accessibility Act asks of books that have audio with their text.

### Themes, motion and depth

- Motion is a user setting with three values: follow the system (`prefers-reduced-motion`, the default), reduce, or full. Reduced motion turns page turns into an instant change or a short fade, shows the 3D book without turning pages in 3D, makes the 3D scroll a plain scroll, and stops the festive themes' moving decorations (falling snow, flying bats), leaving them still. This covers WCAG 2.3.3;
- Nothing flashes more than three times a second (WCAG 2.3.1), and any animation that starts by itself and lasts more than five seconds can be paused (WCAG 2.2.2). The festive themes are tested against both before they ship, and stay off when the user turns them off;
- Every theme is a set of CSS variables, and a test computes the contrast of each pair it uses: 4.5:1 for text, 3:1 for large text, for the boundaries of controls and for focus (WCAG 1.4.3 and 1.4.11). A theme that fails does not ship, the festive ones included;
- The skeuomorphic theme's depth is never the only way to tell something: a pressed button, a selected tab or a field's boundary also changes color, border or an icon, contrasting 3:1, so a user who cannot see the shadow, or a forced-colors mode that removes it, still knows (WCAG 1.4.1 and 1.4.11);
- In `forced-colors` mode (Windows contrast themes), the interface uses the system's colors, drops textures and shadows, which the browser removes anyway, and keeps borders and focus as outlines, which the browser keeps;
- `prefers-color-scheme` chooses between light and dark until the user picks a theme, `prefers-contrast: more` picks the high-contrast theme, and `prefers-reduced-transparency` makes translucent panels opaque ([Media Queries Level 5](https://www.w3.org/TR/mediaqueries-5/));
- Outside the book, the interface works at 400% zoom and 320 CSS pixels of width without scrolling sideways (WCAG 1.4.10), and survives the text spacing of WCAG 1.4.12, as the book already does.

### The books' own accessibility

- On upload, lum reads the accessibility metadata of an EPUB's package document, as [EPUB Accessibility 1.1](https://www.w3.org/TR/epub-a11y-11/) defines it: the schema.org properties `accessMode`, `accessModeSufficient`, `accessibilityFeature`, `accessibilityHazard` and `accessibilitySummary`, and the conformance claim in `dcterms:conformsTo` with its certifier. It stores their standard values on the `Manifestation`, never translated labels, as the project's rule on standards asks;
- The document screen shows them as the W3C [Accessibility Metadata Display Guide 2.1](https://www.w3.org/publishing/a11y/metadata-display-guide/guidelines/) and its [EPUB techniques](https://www.w3.org/publishing/a11y/metadata-display-guide/techniques/epub/) describe: "Ways of reading" and "Conformance" always, even when the book says nothing, then navigation, rich content, hazards, the publisher's summary and further information when the book has them. Where the book says nothing, it shows "No information is available", never a claim that the book is inaccessible;
- The documents screen filters by ways of reading (for example, readable by a screen reader, or with prerecorded audio) and by hazards, and the OPDS feed carries the same metadata;
- lum never builds a profile of a user's needs from their settings or searches: reader settings that may reveal a disability are private to their user, never shown to other users and never sent to external sources, as EPUB Accessibility asks of reading systems.

### Tests

- Every screen is checked by [axe-core](https://github.com/dequelabs/axe-core) through [Playwright](https://playwright.dev/docs/accessibility-testing) (`@axe-core/playwright`), with the tags `wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa` and `wcag22aa`, in each theme and with reduced motion emulated, and any violation fails CI. The reader is checked with a sample book; if axe cannot reach inside the sandboxed frame, a test page shows the same sample unit outside it;
- Automated checks find only part of the problems, about 57% of them by volume in Deque's study of 2,000 audits ([Deque](https://www.deque.com/blog/automated-testing-study-identifies-57-percent-of-digital-accessibility-issues)), so Playwright also runs the main flows with the keyboard alone (sign in, upload, find a book, read it, highlight, write a note) and checks focus at each step;
- `npm run check` fails on Svelte's accessibility warnings, which the compiler raises for missing alternative text, handlers on elements that are not controls and similar faults;
- Before each release, the reader and the main flows are tried by hand with screen readers, following a checklist in the `release` skill: NVDA and JAWS on Windows, VoiceOver on macOS and iOS, TalkBack on Android and Orca on Linux;
- The repository publishes an accessibility statement (the target, what does not meet it yet, how to report a problem) and an issue template for accessibility reports.

### Legal context

lum is free software and sells no service, so these laws do not bind the project itself; they bind some of those who run it, and lum must let them comply.

- **Brazil**: the Lei Brasileira de Inclusão ([Lei 13.146/2015](https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13146.htm), article 63) makes accessibility mandatory on websites kept by companies with a seat or commercial representation in Brazil and by government bodies, following internationally adopted guidelines. An instance run by a school, a library, a company or a public body falls under it. [ABNT NBR 17225:2025](https://www2.camara.leg.br/a-camara/estruturaadm/gestao-na-camara-dos-deputados/responsabilidade-social-e-ambiental/acessibilidade/pdfs/ABNTNBR17225AcessibilidadeDigitalparaWeb.pdf), published in March 2025 and written with Ceweb.br/NIC.br, is the Brazilian technical standard for web accessibility and the reference for applying article 63 ([Teletime](https://teletime.com.br/11/03/2025/abnt-lanca-norma-para-aprimorar-a-acessibilidade-de-sites/));
- **European Union**: the European Accessibility Act applies since 28 June 2025 to e-books and the software dedicated to them when offered as a service. It asks, among other things, that a book not block assistive technology, that its accessibility be discoverable through metadata and that digital rights management not block accessibility features ([EPUB Accessibility: EU Accessibility Act Mapping](https://www.w3.org/TR/2023/NOTE-epub-a11y-eaa-mapping-20231221)). Microenterprises providing services (fewer than 10 people and at most €2 million a year) are exempt ([CCPC](https://www.ccpc.ie/business/enforcement/accessibility/european-accessibility-act-guidelines-for-microenterprises/)), but a library or business in the EU offering books through lum may not be. EN 301 549 V4.1.1, published in September 2026 and moving to WCAG 2.2 AA, is set to become the harmonised standard that presumes conformity ([Davis Wright Tremaine](https://www.dwt.com/insights/2026/09/european-accessibility-act-ict-standards-update)).

### Standards

- [WCAG 2.2](https://www.w3.org/TR/WCAG22/) (ISO/IEC 40500:2025, [W3C announcement](https://www.w3.org/WAI/news/2025-10-21/wcag22-iso)): The conformance target, level AA and the AAA criteria above;
- [WAI-ARIA 1.2](https://www.w3.org/TR/wai-aria-1.2/) and the [ARIA Authoring Practices Guide](https://www.w3.org/WAI/ARIA/apg/), with its [keyboard interface practices](https://www.w3.org/WAI/ARIA/apg/practices/keyboard-interface/): Roles, states and the keyboard behavior of every widget, and which shortcut keys to avoid;
- [DPUB-ARIA 1.1](https://www.w3.org/TR/dpub-aria/) (candidate recommendation): The roles of a book's structure (notes, chapters, page breaks);
- [EPUB Accessibility 1.1](https://www.w3.org/TR/epub-a11y-11/): A book's discovery metadata and conformance claim;
- [Accessibility Metadata Display Guide for Digital Publications 2.1](https://www.w3.org/publishing/a11y/metadata-display-guide/guidelines/) (W3C Publishing Community Group, December 2025): How that metadata is shown;
- [Media Queries Level 5](https://www.w3.org/TR/mediaqueries-5/): `prefers-reduced-motion`, `prefers-contrast`, `forced-colors`, `prefers-color-scheme` and `prefers-reduced-transparency`;
- [EN 301 549 V4.1.1](https://www.dwt.com/insights/2026/09/european-accessibility-act-ict-standards-update) and [ABNT NBR 17225](https://www2.camara.leg.br/a-camara/estruturaadm/gestao-na-camara-dos-deputados/responsabilidade-social-e-ambiental/acessibilidade/pdfs/ABNTNBR17225AcessibilidadeDigitalparaWeb.pdf): The European and Brazilian standards that rest on the same target;
- [WCAG 3](https://www.w3.org/TR/wcag3) (working draft): Followed, not targeted.

## Web API 

### Conventions

- The OpenAPI document is generated from the handlers' request and response types, so those types are the API contract;
- Entities are never sent or received as they are stored: each one has its own response type, and each operation its own input;
- Errors are always Problem Details bodies. Unless an operation says otherwise, a missing resource is `404`, invalid data or a reference to a missing resource is `422`, a duplicate is `409`, and anything unexpected is logged and answered with a bare `500`;
- Every operation requires a bearer token unless it says otherwise, and the OpenAPI document declares it;
- Every operation runs in exactly one database transaction, committed before the response is written, so a client never sees a success that was not saved. Operations that only read run in a read transaction, and those that write take the write lock as they begin;
- Lists are paginated with `limit` (1 to 100, 20 by default) and `offset`, and return the items with a `total_count`;
- Filters that take a value with a standard form apply the same normalization as writes, such as a language tag (`pt-BR` for `PT-br`) or an ISBN;
- Creating something returns `201`.

### Standards

- [OpenAPI 3.1](https://spec.openapis.org/oas/v3.1.0) and [JSON Schema](https://json-schema.org/) (2020-12): The API contract;
- [HTTP Semantics](https://www.rfc-editor.org/rfc/rfc9110) (RFC 9110): Methods and status codes;
- [Bearer Token Usage](https://www.rfc-editor.org/rfc/rfc6750) (RFC 6750): Authentication;
- [Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457) (RFC 9457): Error bodies.

### System

The System domain holds the instance settings the administrator may change while lum runs. It provides the following entity:

- `SystemSettings`: What the administrator changed through the API, in a single row. A setting the administrator never changed is unset there.

#### Domain Rules

- The settings the administrator may change are, grouped and named as in the configuration file: `instance.name`, `auth.registration`, `auth.user_visibility`, `documents.download`, `reading.visibility`, `annotations.visibility`, `library.layout`, `library.template`, `metadata.sources`, `metadata.agent_sources`, `reader.fetch_ahead` and `reader.fetch_behind`. The others (address, database, data directory, secret, token lifetime, log level and upload limit) need a restart and come only from the configuration file and the environment;
- Each setting in force is, by precedence: the default, then what the administrator saved, then the configuration file, then the environment. A setting the file or the environment sets is locked: the administrator cannot change it, so a declarative deployment stays the source of truth;
- What the administrator saved for a setting the file or the environment now locks stays saved, unused, and applies again if the key leaves the file and the environment;
- `GET /system/settings` shows every setting with its value in force and whether it is locked. `PATCH /system/settings` takes new values, in the same groups; settings left out stay as they are. A change to a locked setting answers `409` and nothing is changed, a blank instance name, an invalid template, an unknown metadata source or a negative page count answers `422`, and anyone but the administrator gets `403`;
- `GET /system/settings/public` shows every signed-in user, never an anonymous visitor, the settings in force that decide what choices are theirs, and only those: `auth.user_visibility`, `documents.download`, `reading.visibility`, `annotations.visibility` and how far the reader may fetch (`reader`), in the same groups, with their values alone. A setting goes there only if every user may see it;
- A change applies at once: every request and every job reads the settings in force;
- A new library layout or template schedules the arrangement of the whole library, which moves the stored files in the background. One waiting or running per layout and template is enough, so a change made while an arrangement runs schedules another;
- Turning every metadata source off cancels the lookups still waiting, without asking any source, and turning every agent source off does the same for profiles, which are looked up once a source is on again.
- `instance.name` is what clients show for the instance, such as the name of the library that runs it: `lum` by default, trimmed, never blank and at most 100 characters.
- `GET /server` describes the instance to a client before anyone logs in, so it needs no token: its name, the version of lum it runs, its `auth.registration` setting in force, and `needs_setup`, true while no account exists, when the next one to register becomes the administrator.

#### Standards

- [Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457) (RFC 9457): The `409` and `422` bodies.

## Startup Routine

The startup routine is responsible for initializing the application and its dependencies. `main` only hands the process's environment, file reader and context to `run`, which performs the following steps and returns the error that stops any of them, for `main` to log before exiting with a failure:

1. Load the configuration from the TOML file, when one is found, and from environment variables, which override it, stopping with every invalid setting listed at once;
2. Set the log level, and log which configuration file was read;
3. Apply the database migrations the SQLite database has not run yet, stopping if one fails or leaves a row without its parent, then open the database, always with foreign keys on;
4. Create the token and hashing services;
5. Apply the job queue's migrations;
6. Open the storage root, creating the directory if it does not exist;
7. Read the system settings in force, start the job queue, and schedule the arrangement of the library unless its layout in force is `flat`;
8. Build the API under `/api/v1`, with its OpenAPI document at `/api/v1/openapi.json`, which names `/api/v1` as its server so its paths are relative to it, and its reference at `/api/v1/docs`; a path under `/api/v1` no operation takes answers a `404` problem. Then require the bearer token on the operations that declare it, and register the handlers on it;
9. Serve the web interface on every other path: a file of its build when the path names one, its page otherwise, so the browser routes it. Files named after their contents (`/_app/immutable/`) may be cached for a year, the rest is revalidated on every load. A lum built without the interface says how to build it;
10. Listen on the configured address, stopping if it is taken, and serve the incoming requests;
11. On `SIGINT` or `SIGTERM`, or when its context ends, stop taking requests and jobs, and give the running ones 30 seconds to finish. Jobs cut short run again on the next start.

