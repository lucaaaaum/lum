# Roadmap

## Foundations

### Conventions

- [x] Unit of work (`uow.Manager`) with `read` / `write` routers and `toStatusError`.
- [x] DTOs and their entity constructors in `internal/application`.
- [x] `Id` instead of `ID` in hand-written identifiers.
- [x] Enums the domain needs (contribution roles, identifier schemes) in `internal/domain`, bound through `GoType`.
- [x] FK columns named `<edge>_id` (`country_begun_agents`, `country_ended_agents`, `file_documents`, `manifestation_documents`, `user_documents`, `work_expressions`, `manifestation_identifiers`, `country_origin_works`).

### Database

- [x] Versioned migrations (golang-migrate and Atlas) instead of `Schema.Create`.

### Configuration

- [x] TOML configuration file, with precedence default < file < environment.

### Secrets

- [ ] Secrets stored in the database (AI provider keys, modlet credentials) encrypted with a master key from the configuration (`LUM_SECRET_KEY` / `LUM_SECRET_KEY_FILE`).
- [ ] Stored secrets never returned by the API, only their last characters; they can be replaced or deleted.

### Tests

- [x] At least 90% code coverage of the hand-written code, required by CI on every pull request and before every release.

### Releases

- [x] CI on every PR: `nix build` and `go test ./...`.
- [x] Release rules check on PRs into `main` and `support/vN`.
- [x] Release workflow: version tag and binaries on merge.
- [x] NixOS module (`services.lum`), with every setting of the configuration file and secrets from outside the Nix store (sops-nix, agenix).

## Documents

### Storage

- [x] Human-readable library layout (author / work / manifestation), built from the catalog.
- [x] Move the file and update `File.path` when catalog metadata changes, behind a setting (`LUM_LIBRARY_LAYOUT`).
- [x] Library path template, as a setting (`LUM_LIBRARY_TEMPLATE`).
- [x] Library layout and template in the TOML configuration file.
- [x] Library layout and template editable by the administrator through the API.
- [x] Library layout and template editable by the administrator through the interface.
- [ ] Name that stands for a missing author (`Various`), as a setting.
- [x] Arrange the files stored before the layout existed, under another template, or while it was `flat`, on every start.
- [ ] Arrange the files a catalog edit moves (agent renamed, title corrected), once catalog editing exists.
- [x] Endpoint to download a Document's file.
- [x] Download name (`Content-Disposition`) from the Document's own catalog data.
- [ ] Download name template, as a setting.
- [x] `LUM_DOCUMENT_DOWNLOAD` (`allowed`, `forbidden`, `owner_choice` by default) and a per-Document `downloadable` choice, the owner always allowed.
- [x] `downloadable` accepted on upload by the API; uploads from the interface use the user's default.
- [x] Reader endpoints for EPUB: the spine and each resource served on its own, so the raw file never reaches the reader.
- [x] Cache of the publication of each File, so a large book is not read whole again each time it opens.
- [ ] Size of the publication cache as a setting.
- [ ] A PDF page sent without reading its whole file again.
- [x] Reader endpoints for PDF: each page served on its own (pdfcpu, no CGO).
- [ ] PDF pages' text length, so progress weighs each page by its text.
- [ ] Reading PDFs pdfcpu's validation rejects, as PDF.js would.
- [ ] Readium LCP (ISO/IEC 23078) protected downloads, with the EDRLab certificate and Thorium setup left to the instance administrator.
- [x] Decide: author directory from `name` or `sort_name`.
- [x] Decide: second level from the Work or the Expression.
- [x] Decide: moving uncataloged files into the library once cataloged.
- [x] Decide: several authors, no author (anthologies) and omnibus editions.
- [x] Decide: shape of the storage interface (a path or a domain entity).

### Conversion

- [ ] Native integration with autran, converting PDFs, scanned or not, into EPUBs.
- [ ] Instance setting to turn conversion off, and the path to the autran program.
- [ ] Decide: conversion on upload or on request, and whether the EPUB becomes another Document beside the PDF or replaces it.
- [ ] Decide: autran run as a program lum calls, or linked into lum as a Go library.

### Two-way sync with the folder

- [ ] Periodic scan.
- [ ] Reconciliation between the files in storage and the File rows.

### Integrity

- [ ] Last-modified time and a state (`present`, `missing`, `modified`) on `File`; missing Files are marked, never deleted.
- [ ] Cheap check (size and last-modified time) when opening a Document, full SHA-256 in the periodic scan.
- [ ] Warn before opening a file changed by hand.
- [ ] "Update signature" action.

### Metadata extraction

- [x] Tell `dc:creator` from `dc:contributor` in `documents.Contributor`.
- [ ] PDF metadata extraction.
- [x] Cover image of a Document, read from the EPUB's package and served by the API.
- [ ] Cover image of a PDF, drawn from its first page.
- [ ] Cover image from the metadata sources, for files that carry none.
- [x] Cover thumbnails sized for the grid, so a screen of covers does not fetch every full image.
- [ ] Small covers of a library stored before drawn ahead, in the background, instead of when first asked for.
- [ ] Portraits of authors sized for where they show, as covers are.
- [x] Keep every role a contributor declares, with its scheme.
- [x] Drop contributors named after software (calibre, Sigil…).

### Users and sharing

- [x] Document `visibility` (`private` / `public` to the instance's users), set on upload and by the owner, defaulting to the user's setting.
- [ ] Documents visible without login (public to anyone), as a third visibility level.
- [x] Per-user data (holding): reading status, rating, progress.
- [x] Reading visibility (`private` by default), as a user default and per reading, which the administrator may keep private for everyone (`LUM_READING_VISIBILITY`).
- [ ] Automatic reading status (`reading` on opening, `read` at the end) turned off, as a user setting.
- [x] Finish date of a reading, set when the book is finished and editable (DESIGN.md R94).
- [ ] Average rating of a book, from the readings other users of the instance made visible.
- [ ] Ratings from other platforms beside the instance's average.
- [ ] Decide: average rating per Document, Manifestation or Work.
- [x] Opening an abandoned book takes it up again (`reading`), as a user setting on by default.
- [ ] A user's readings summed up per Work, across the copies of it they read.
- [ ] Who may upload Documents (`everyone` by default, or `admin` only, leaving the other users read-only), as an instance setting.
- [ ] Configurable behavior for a deleted user's Documents.
- [x] Removal of a Document by its owner, told first how many annotations it has and from how many users, private ones aside; everyone's annotations are kept.
- [x] File deleted with the last Document that has it.

### Shelves

- [x] Shelves: a Document on any number of shelves, a shelf holding any number of Documents.
- [x] Shelf visibility: `private` (its owner) or `public` (every user of the instance), each user seeing on it only the Documents they see.
- [x] Default visibility of new shelves (`private`), as a user setting.
- [x] Instance shelves, defined by the administrator for every user.
- [x] Decide: who may put Documents on an instance shelf (the administrator).
- [ ] Users' contributions to the instance's shelves, allowed on each shelf by the administrator (the administrator alone by default).
- [x] Decide: whether a shelf holds Documents or catalog records (Documents).
- [ ] Order of a shelf chosen by its owner, instead of the newest first.
- [ ] "Want to read" shelf that receives the books just added (DESIGN.md R93).
- [ ] Automatic "Finished" shelf, with a timeline of the books finished (DESIGN.md R94).
- [ ] Dynamic shelves defined by rules, which can be pinned to the home screen (DESIGN.md R96).

### Annotations

- [x] Highlights and comments on a selected passage, following the W3C Web Annotation Data Model, anchored with EPUB CFI and a text quote (EPUB) or a page and a text quote (PDF).
- [x] Annotation visibility (`private` / `public`), chosen before publishing, seen only by users who see the Document, which the administrator may keep private for everyone (`LUM_ANNOTATION_VISIBILITY`).
- [x] Default visibility of new annotations (`private`), as a user setting.
- [ ] Likes and dislikes on public annotations.
- [ ] Replies on public annotations.
- [x] Endpoint listing a Document's annotations: the user's own and the public ones.
- [x] Notes shown beside the passage they are on.
- [ ] Notes shown only when pointing at their passage, as a profile setting.
- [x] Markdown in notes, drawn without trusting HTML.
- [x] Export of the user's highlights, notes and bookmarks, of one book or of all, as Markdown and as W3C Web Annotations (JSON-LD).
- [ ] Export as EPUB Annotations 1.0 (a zipped annotation set per book), once it is a W3C Recommendation.
- [ ] Export of highlights and notes into an Obsidian vault (DESIGN.md R100).
- [ ] Import of W3C Web Annotations (JSON-LD), found again in the book by their EPUB CFI or text quote.
- [ ] PDF annotations exported as XFDF (ISO 19444-1) and written into a copy of the PDF (ISO 32000-2), for PDF readers.
- [ ] Export of a group's highlights alone, from the group's screen.
- [ ] Decide: whether the Markdown export names its parts (notes, groups, dates) in the user's language, instead of using no word of its own.
- [ ] Highlight colors, including new ones the user creates.
- [x] Highlight groups the user creates, theirs across every book, each with a name and a color ("Spelling mistakes", "Well-turned phrases", "To review"…), chosen when highlighting.
- [x] Highlights filtered by group in the annotations panel.
- [x] Screen of a highlight group, with its passages from every book, each opening the book there.
- [x] Highlights over one another, even on the very same passage, each with its own group and note.
- [x] A highlight's ends dragged to stretch or narrow its passage, as an e-reader's selection is, with a mouse or a finger, a word at a time, and buttons that do the same from the keyboard.
- [ ] Highlight ends dragged past the end of a unit, onto the next chapter.
- [ ] Handles that move a highlight's ends by a character instead of a word, as a setting.
- [x] A highlight in several groups at once, put in and taken out of them by selecting its passage again or from its form, each group underlining it in its color.
- [x] Highlights of the very same passage made before a highlight could be in several groups merged into one, keeping the one with a note.
- [ ] User setting: which group gives a highlight in several its fill color (the first it was put in).
- [x] Highlight groups of one book alone ("Characters" in a novel), created while highlighting in it, offered beside those of every book and kept when the book is removed.
- [x] A book's group widened to every book, and a group of every book narrowed to the one book its passages are in.
- [x] The groups of a book listed in the reader, renamed, recolored and deleted there.
- [x] Groups screen filtered by those of every book and those of one book.
- [x] User setting: whether a group created while reading is the book's own by default (off).
- [ ] Passages of a group moved to another or taken out from the group's screen, several at a time.
- [ ] Highlights that run across the pages of a PDF.
- [ ] Screen with every annotation the user sees, on every book: their own, those of removed Documents included, and the public ones of others, searched by passage and note.
- [x] Annotations kept when their Document is removed.
- [ ] Annotations moved by their user from one Document to another, those of a removed Document included, as when a book removed by accident is added again.
- [ ] Popular highlights: the most highlighted passages of a book.
- [x] Instance setting to turn public annotations off.
- [ ] Instance setting to turn reactions and popular highlights off.
- [ ] Instance setting to turn annotations and comments off altogether (on by default).
- [ ] Limits on annotations and comments (how many per user over a period, and their length), as instance settings with defaults.
- [ ] Moderation state on public annotations and replies (`published`, `pending`, `hidden`).
- [ ] Native modlet support: public annotations and replies sent to a modlet instance as reports, its verdicts applied to their moderation state.
- [ ] modlet address, credentials and profile, as instance settings (off by default).
- [ ] Decide: moderation before or after publishing, and what a `negative` or `inconclusive` verdict does.
- [ ] Decide: popular highlights per File or per Manifestation, since positions differ between files of one edition.
- [ ] Decide: whether private highlights count, anonymously, in popular highlights.
- [ ] Decide: replies nested or one level deep.
- [ ] Free annotations not tied to a selected passage: handwriting and drawings with a stylus or a finger (tablets, drawing tablets), and free text, anywhere on the page.
- [ ] Pen pressure and tilt in handwriting (Pointer Events), and an eraser.
- [ ] Free annotations anchored to the place in the text where they were made (unit, EPUB CFI and text quote), so they follow the text on any screen.
- [ ] Decide: how a drawing follows reflowable text whose pages break differently on each screen (anchored to a paragraph and scaled with it, or tied to the profile and page size it was drawn on).
- [ ] Decide: how drawings are stored (strokes after W3C InkML, or SVG paths) inside a W3C Web Annotation.

### Mentions in the text

- [ ] Mentions of agents in a book's text (Augustine, Gregory, "the Philosopher"…) found once per File, in the background after it is cataloged, never while the reader waits.
- [ ] Mentions kept as W3C Web Annotations with the `identifying` motivation, the Agent as body, anchored like highlights (unit, EPUB CFI and text quote).
- [ ] Pointing at or focusing a mention in the reader previews the agent's card, as an author link does elsewhere.
- [ ] Mentions found by matching the names and aliases of the catalog's agents, in every language their profiles hold, over the whole text in one pass (Aho-Corasick).
- [ ] Lists of names lum brings for agents a library may not hold (Church Fathers, classical, medieval and modern authors), from Wikidata, with the epithets a tradition uses ("the Philosopher" for Aristotle, "the Apostle" for Paul, "the Master" for Peter Lombard).
- [ ] Conventional abbreviations of authors and works ("Aug.", "Greg.", "De Civ. Dei", "Ethic."), so a cited work names its author.
- [ ] Agents a mention names that the library does not hold created with only their profile, kept while a mention points at them.
- [ ] Ambiguous names (Gregory the Great or Gregory of Nyssa) settled by the work cited beside the name, the dates of the book's own author (whom they cite lived before) and the reading the same book already took, and left unlinked when still unsure.
- [ ] What the book itself marks (`doc-biblioref` and `doc-noteref` links, notes and bibliography entries) used before any guess.
- [ ] Biblical references (book, chapter and verse, in Portuguese, Latin, English…) found as OSIS references, previewed with the passage and opened in a Bible the user sees in lum.
- [ ] Mentions corrected from the reader: confirm one, reject it, link it to another agent, or mark a name the search missed.
- [ ] Optional pass by the instance's AI provider for names no list knows, sending the book's text only when the administrator turns it on.
- [ ] Instance setting to turn mention finding off, and a profile setting to hide mentions in the reader.
- [ ] Decide: mentions kept per File or per Manifestation, since positions differ between files of one edition.
- [ ] Decide: readers' corrections shared with every reader of the Document or kept by each user.
- [ ] Decide: lists of names bundled with lum or downloaded from Wikidata when the administrator asks.

### Fixes

- [x] Size limit on multipart uploads.
- [x] 422 instead of 500 for upload file names over 255 bytes.
- [x] `original_filename` in `DocumentDto`.
- [x] `GetDocument` response with a `Body`.

## Auth

- [x] Token required on every endpoint but register and login.
- [x] Normalize the username with PRECIS before the login query.
- [x] `admin` role: the first registered user becomes admin.
- [x] `LUM_REGISTRATION` (`closed` by default: only the admin creates accounts).
- [x] `LUM_USER_VISIBILITY` (`public`, `private`, `user_choice` by default, with users private unless they choose).
- [x] User settings entity, with the default visibility of new Documents (`private`) and of the profile.
- [x] `GET /users/me` and `GET` / `PATCH /users/me/settings`.
- [x] Instance settings editable by the admin through the API (`/system/settings`), locked where the configuration file or the environment sets them.
- [x] Invitation links, with optional expiry and limit of uses, revocable by their creator and the administrator.
- [x] `LUM_REGISTRATION` `admin_invitations` and `invitations`: registration through the administrator's links or any user's.
- [x] Screens for the user's own links and for every valid link of the instance.
- [x] Screen for the administrator to create accounts.
- [ ] Setting for how many invalid invitation links a client may present, and in how long.
- [ ] Trusted reverse proxies, so limits count each client by the address the proxy forwards.
- [ ] Show the administrator which accounts each invitation link created.
- [ ] Admin endpoints to change roles and delete accounts.
- [ ] Revoke tokens on logout and password change.
- [ ] Sign-in through OpenID Connect (DESIGN.md R99).

## Catalog

### Cataloging

- [x] Map extracted metadata to Work, Expression, Manifestation and Agents.
- [x] Match existing Manifestations, Agents, Works and Expressions.
- [x] Drop placeholder values ("Unknown", "Desconhecido"…) when cleaning metadata.
- [ ] Similar Agent names as suggestions in the review queue, never merged automatically.
- [x] Fill missing data from external metadata APIs.
- [x] Identify a document by hand through the metadata sources, cataloged or not (`LUM_DOCUMENT_IDENTIFICATION`: `admin`, `owner`, `owner_choice` by default, `everyone`, with a per-Document `others_may_identify`).
- [ ] Undo an identification, or go back to what the file says (DESIGN.md R80).
- [ ] Edit a document's catalog data by hand, for books no source has (DESIGN.md R98).
- [ ] Covers in the results of an identification, served through lum.
- [ ] Identify several documents at once.
- [ ] Review queue for files that cannot be matched.
- [ ] Inbox folder: files dropped in it are imported, cataloged and sent through the review queue (DESIGN.md R97).
- [ ] Setting to turn the review queue off: merge what it can automatically, or always create new records without asking.
- [ ] v0.6.0: Decide: review queue item kinds, ownership, accept and reject, API (needed by the inbox tray of Physical objects).
- [x] Move the metadata mapper out of `internal/domain` into `internal/application`.
- [x] Decide: sync or async cataloging, providers, precedence between file and API data, privacy setting.
- [x] River job queue on SQLite, with `uow.Transaction(ctx)` to enqueue in the unit of work.
- [x] Metadata source contract in the domain, and the Open Library adapter.
- [ ] Google Books and Amazon as metadata sources (DESIGN.md R98).
- [x] Setting that lists the active metadata sources.
- [ ] User-configurable precedence between file and source data.
- [ ] Per-user choice of metadata sources, within those the instance enables.
- [ ] Configurable lists of placeholder values and of software contributors to drop.
- [x] Decide: MARC relator codes outside the role enums, and the level of `ill`.
- [x] MARC relator list and code ↔ role mapping in `internal/domain/catalog`.
- [x] `relator_code` on the contribution entities.

### Reading

- [x] `GET` by id and listing of Manifestations, Works, Expressions and Agents, with summaries of linked records embedded.
- [x] `DocumentDto` with a summary of its Manifestation (title, authors, publication date) instead of `manifestation_id`.
- [x] Nested routes for composition (`/works/{id}/expressions`, `/agents/{id}/names`, `/agents/{id}/relations`), filters for N:N links (`?work_id=`, `?agent_id=&role=`).
- [x] Catalog records visible only through a Document the user can see.
- [x] Sort key column (folded `sort_title` / `sort_name`) as the default order.
- [x] `?q=` substring search on the match key columns.
- [x] Document listing filtered by any number of combined filters (author, language, reading status, rating, shelf…).
- [ ] `?sort=` to choose another order.
- [ ] Locale-aware collation (UCA / CLDR).
- [ ] Full-text search (SQLite FTS5).
- [ ] Recompute the match and sort keys of rows written before those columns existed (migrations only approximate them with `lower()`).

### Modeling

- [ ] Series, with fractional numbering.
- [ ] Subjects (Thema).
- [ ] Hook that allows `publication_countries` only on `publisher` contributions.
- [ ] Seed the `Country` table from ISO 3166-1.
- [x] Agent biography, portrait and quotes filled from external sources (Open Library, Wikidata, Wikipedia, Wikiquote, Wikimedia Commons), like the metadata of editions.
- [x] Agent source contract in the domain, and the Open Library and Wikimedia adapters, asked in turn, each filling what the ones before left.
- [x] Agent identifiers (Wikidata, Open Library, VIAF, ISNI).
- [x] Setting that lists the active agent sources.
- [x] Decide: portraits stored by lum or linked to their source, and how their licenses are shown.
- [ ] Notable works an Agent is known for, kept even when the library holds none of their Documents.
- [ ] Look agent profiles up again after a while, and on request.
- [ ] Per-user choice of agent sources, within those the instance enables.
- [ ] Edit an Agent's identifiers, and choose its profile's portrait and texts by hand.
- [ ] Profiles of collective agents (publishers, organizations).
- [ ] Biographies and quotes in languages beyond the interface's.
- [ ] Orphan cleanup of Agents no longer referenced.

## Physical books

- [ ] Physical copies of a book in the library, read outside lum, with no file.
- [ ] Decide: a physical copy as a Document without a File, or an entity of its own (both FRBR's Item).
- [ ] Decide: copies, locations and loans following a library standard (MARC 21 Holdings, BIBFRAME Item, NCIP).
- [ ] Instance's physical copies, added and managed by the administrator.
- [ ] Users' own physical copies.
- [ ] Location of a physical copy (building, room and bookcase), with no control of who has it.
- [ ] Loans: a user borrows a physical copy from its owner, the instance or another user.
- [ ] Decide: whether a copy is either lent through lum or only located, or both at once.
- [ ] Decide: how a loan starts and ends (request, the owner's approval, due date, return).
- [ ] Decide: who sees a user's physical copies, and the instance's.
- [ ] Decide: how physical copies appear on the documents screen, the document screen, the filters and the shelves.

## Clients

### Server

- [x] Instance name, as a setting the administrator changes (`LUM_INSTANCE_NAME`).
- [x] API under `/api/v1`, leaving the other paths to the interface.
- [x] `GET /api/v1/server`, without a token: name, version, registration and whether the instance needs its administrator.
- [x] Web interface built into the binary and served by lum.

### Web interface

- [x] SvelteKit (single-page application) and shadcn-svelte in `web/`.
- [x] Typed API client generated from the OpenAPI document.
- [x] Interface in English and Portuguese, following the browser's language.
- [x] Language choice, as a user setting.
- [x] "Paper and light" theme for the library, menus and bars, the default look: light skeuomorphism with paper sheets on one scale of elevation, a single light from above, frosted glass only on the top bar, covers with a spine, and the accent only on the main action (DESIGN.md R21, R24, R32–R38, R42).
- [x] "Paper and light" in the reader: a thin ribbon bookmark in the cover's color, notes as raised paper, and a soft highlighter (DESIGN.md R22, R29, R36).
- [x] "Card-catalog desk" theme for the library, menus and bars, optional: medium skeuomorphism after a 1950s public library, with the screen's content in a manila folder on a felt desk, the navigation as its cardboard tabs and cards as catalog cards (DESIGN.md R24, R28, R29).
- [x] "Card-catalog desk" in the reader: a card bookmark on a string, sticky notes, colored-pencil highlights (DESIGN.md R22, R29).
- [ ] "Card-catalog desk" in the documents grid: typed catalog cards beside the covers (DESIGN.md R29).
- [x] "Reading cabinet" theme, optional and never the default: strong skeuomorphism after a 19th-century study, with wood, stitched leather, paper labels, a satin ribbon bookmark and ruled index cards for notes (DESIGN.md R24, R28, R29).
- [x] Study of real wood, leather and binding before building the "Reading cabinet" theme: grain, color, wear and how light falls on them, from photographs of furniture and bookbinding, so its materials do not look artificial (DESIGN.md R9, R43).
- [x] Theme choice, as a user setting.
- [ ] Default theme, as an instance setting.
- [ ] Instance setting that lets users choose their theme (allowed by default) or holds everyone to the default.
- [ ] Seasonal festive themes (Christmas, Halloween…) turned on by themselves in their season, and turned off as a user setting (DESIGN.md R23).
- [ ] E-ink theme: black and white, hard shadows, reduced motion and paged menus (DESIGN.md R26).
- [x] The previous version of a theme that changed much in a release offered for a while (DESIGN.md R31): the plain theme keeps the look lum had before its themes.
- [ ] The plain theme removed once the themes have settled (DESIGN.md R31).
- [x] Covers with a spine drawn on their left edge and a shadow that lifts them off the screen (DESIGN.md R42).
- [x] The angle the books on a shelf are seen from, as a user setting: from the front, from above, from above and turned, and from the side with or without perspective, with the shelf at the same angle (DESIGN.md R125).
- [x] Books as thick as their pages make them (DESIGN.md R125).
- [ ] The page count of the printed edition from the external catalogs, before the one counted from the file.
- [ ] Default angle of the books, as an instance setting.
- [ ] Books bound on the right, for scripts read from right to left, turned the other way (DESIGN.md R125).
- [x] One shelf under each row of books, from wall to wall of the case, in every theme (DESIGN.md R95, R107).
- [x] Text on a panel or label of the theme's material, never straight on its background (DESIGN.md R109).
- [x] The page of the reader in its profile's color whatever the book paints itself.
- [ ] The weaker themes brought to the level of the reading cabinet.
- [x] The book laid on a bench in the reader, with room around the page and the bench in the theme's material, following the reader's palette (DESIGN.md R22, R108).
- [x] Portraits drawn as objects, as covers are, with the author's initials when there is no picture (DESIGN.md R29, R42).
- [x] Reader profile settings in two levels: colors, typeface and size up front, every setting in an advanced mode (DESIGN.md R12).
- [ ] Ready-made suggestions beside the simple level's settings (DESIGN.md R12).
- [ ] Live preview of every setting, also while its control is dragged (DESIGN.md R13).
- [ ] Reader profiles and themes exported, imported and shared (DESIGN.md R14).
- [ ] Any user option turned off by the administrator, and hidden from the interface once off (DESIGN.md R11).
- [ ] Undo or a trash for everything that deletes (DESIGN.md R80).
- [x] Interface build and checks in the Nix build and CI.
- [x] Sign-in, first setup and registration screens.
- [x] Documents screen: list and upload.
- [x] Documents screen as a grid of covers.
- [x] Author screen (portrait, biography, quote, identifiers, works) and a card that previews an author when their link is pointed at or focused.
- [x] Author links and cards in the documents grid, annotation groups and the reader, where the name now sits inside another link.
- [x] Author screen laid out as a document's: the portrait in the cover's place, sections between rules, and the author's books on shelves as in the list, a page at a time (DESIGN.md R21, R102).
- [ ] Agents' works on the author screen as links, once works have screens of their own.
- [ ] "Continue reading" at the top of the documents screen: the books the user opened last, each opening where they stopped.
- [ ] How many books "Continue reading" shows, or none, as a user setting.
- [ ] "Reading now" as the home screen, with the books in progress always in view (DESIGN.md R93).
- [ ] A moment of its own when a book is finished (DESIGN.md R94).
- [ ] Quotes from great books of world literature on the sign-in screen and while screens load, in the interface's language.
- [ ] Instance setting to turn the quotes off, and quotes of the administrator's own choosing.
- [ ] Decide: where the quotes come from (a collection bundled with lum, from public-domain works and translations, or the instance's own catalog).
- [ ] Author screen: biography, portrait, magnum opus (even when the library does not hold it) and a famous quote.
- [ ] Grid or list, as a user setting.
- [ ] Other books by the same author or in the same series shown without leaving the list (DESIGN.md R102).
- [ ] Search results as a comparison page, with synopsis, rating and series (DESIGN.md R104).
- [ ] Tags on documents, and a tag browser where each click switches a tag between including and excluding and dropping a book on a tag applies it (DESIGN.md R103).
- [ ] Books dragged and flung onto a shelf, the gesture's momentum choosing where they land (DESIGN.md R48).
- [x] Filters on the documents screen, any number of them combined.
- [x] Shelves in the interface: creating them, putting Documents on them and browsing them.
- [x] Choosing a shelf's Documents from the shelf's own screen, searched and a page at a time.
- [x] Every list the interface offers to choose from (authors, shelves, documents) searched on the server and paged, never loaded whole.
- [ ] Other users' readings on a document's screen paged, instead of the first 100.
- [ ] Upload prompt on every upload, listing every file sent at once, with each file's choices (owner's note, visibility, downloadable), starting from the user's defaults, and an "apply to all".
- [x] Drag and drop over the whole documents screen, with a drop overlay shown only while dragging.
- [x] Upload button at the top of the screen.
- [x] Upload icon and message only while the user has no documents.
- [ ] Upload controls hidden from users who may not upload.
- [x] Document screen: detail, edit and download.
- [x] Book's summary on the document screen, from its file or an external source, with where it came from.
- [x] Owner's note on a document, shown as a slip of paper on its screen.
- [x] Controls in the same place in every theme, checked in CI (DESIGN.md R21).
- [x] Navigation at the foot of the screen on a phone (DESIGN.md R112).
- [x] Every screen whole on a phone whose system enlarges the text (DESIGN.md R128).
- [x] The reader's bars hidden and shown by a tap in the middle of the page (DESIGN.md R129).
- [ ] What a tap on each part of the page does, as a profile setting.
- [ ] Metadata chooser: which source's summary, and other fields, a document shows.
- [x] Reader screen: pages or scrolling, table of contents, position and progress.
- [ ] Downloads the browser saves as they arrive, through a link that needs no bearer token.
- [x] User settings screen.
- [x] System settings screen, for the administrator.
- [x] One Settings entry in the top bar, from which the administrator reaches the instance's settings and accounts.
- [x] Document screen in panels and tabs: reading, shelves, details and settings, with the book's accessibility behind a button (DESIGN.md R105).
- [x] Settings as menus and switches beside their text, side by side where there is room (DESIGN.md R110, R111).
- [x] Settings saved from a bar that follows the user and with `Ctrl+S` (DESIGN.md R111).
- [ ] Warning before leaving a settings screen with unsaved changes.

### Physical objects

The same object for each action in every theme, which changes only its material (DESIGN.md R113–R124).

- [x] The rules for objects in DESIGN.md (R113–R124).
- [x] One mark on the page in every theme: ink under the letters in the first group's color and a line under it for each group more, with the theme changing only the ink's tone (R113).
- [x] One bookmark in every theme, the plain one included: a ribbon that hangs in the margin of its own page alone, with its name near the tip, removed by pulling it back up, with undo (R113, R114, R117).
- [x] One note in every theme: a sticky note with no point, stuck in the margin with its top at the passage's first line, beside a line drawn in the margin along the passage in the group's color; pointing at either brings out the other, and a note moved down names the start of its passage (R113, R120).
- [ ] Annotation case, designed anew: the first one, a tin in the reader's bar with the highlighter, eraser and note pad, was taken out (R113–R118).
- [ ] Pencil and pen in the annotation case, between the highlighter and the eraser, once drawing by hand is built (R113).
- [x] Group palette under a selected passage: color pans, each with its name, "New color" to create a group, and Highlight, Note and Copy below (R113, R117).
- [x] The note on a passage shown in a card when the passage or its icon is pointed at.
- [ ] Setting that turns off the card of a note pointed at.
- [x] Form of a highlight reduced to the note, the groups and one row of actions (R130).
- [x] The handles that stretch or narrow a highlight as paper tabs stuck to its ends, lifted when pulled: the same in every theme, which changes only their material (R113, R114, R119).
- [x] Annotations panel as a notebook with one tab per group, "All" first, each annotation a card holding its passage, note and page (R113).
- [x] A shelf keeps each book's place: opening a book takes its cover off the shelf, leaving its gap, and going back puts it in the same place (R95, R113).
- [ ] v0.6.0: Filters as catalog guide cards, front to include and back to exclude, held on the rod while on (R103, R113). Needs the filters that exclude below.
- [ ] v0.6.0: Filters that exclude: each filter of the documents screen (author, shelf, language, accessibility and the rest) taken to include or to exclude, in the API, in the address (`documentsHref`) and in the filter bar, still paged and filtered in the database (R103).
- [x] Reader profile with type specimen cards showing the open book's text, and a printer's ruler for the line length, the values still typed by those who want to (R12, R13).
- [x] The reader profile's typeface and colors chosen in dialogs, the colors on a sample that follows them as they change (R13, R111).
- [x] The theme chosen from the top bar, beside light or dark, each shown by a small preview (R13, R111).
- [ ] v0.6.0: Uploads through an inbox tray, each file a sheet with its state written: arriving, reading metadata, ready for review (R79, R97). Needs the review queue: its decision and its API, below in Imports, at least for files sent through the interface.
- [x] Progress as the edges of the leaves at each side of the reader (R70).
- [x] v0.6.0: Date stamp on a book's record: a slip with the days it was started and finished, one line for each time it was read, stamped as the status changes and editable (R94).
- [x] v0.6.0: Dates of a reading: the days each reading of a book started and finished, set as its status changes, editable by its user, with the migration that adds them (existing readings have none) (R94).
- [ ] Dates of a reading known only by their year or month (EDTF).
- [ ] A reading from before lum added by hand to the slip of a book's dates.

### MCP

- [ ] MCP server with every capability of the API, acting with the permissions of the user it authenticates as.
- [ ] Tokens with narrower permissions than their user's (read-only, no administration), for the MCP and other integrations.
- [ ] Instance setting to turn the MCP server off (on by default).
- [ ] Decide: MCP transport (streamable HTTP in the lum binary, stdio) and authentication (OAuth 2.1 as the MCP specification asks, or personal tokens).

### Integrations

- [ ] OPDS catalog of the documents a user sees (DESIGN.md R99).
- [ ] Reading progress synced with KOReader (DESIGN.md R99).
- [ ] Send to Kindle (DESIGN.md R99).

### Reader

- [ ] One reader for every format, with one adapter per format (EPUB, PDF, plain text, Markdown).
- [ ] Decide: foliate-js as the base of the renderer (DESIGN.md R75).
- [x] Book loaded in parts through paginated API requests.
- [x] Images fetched as they come close to the screen, with their size known beforehand.
- [x] Fetching ahead (up to 10 pages forward and 5 back by default), as an instance limit and a user setting within it.
- [ ] Publisher's styles on or off, as a reader setting.
- [ ] Fixed-layout EPUBs in the reader.
- [x] PDF pages drawn by PDF.js inside the sandboxed frame, with their text selectable.
- [x] PDF pages fitting the screen when turning pages, and its width up to 125% of their size when scrolling.
- [ ] PDF page zoom, as a profile setting.
- [x] Up to four pages of a PDF side by side, by the same profile setting as the columns of text.
- [ ] First page of a PDF alone, so facing pages pair as in print, as a profile setting.
- [ ] Decide: one setting for columns of text and pages of a PDF, or one for each.
- [x] Two, three or four columns of text at once in the reader, instead of only one, as a profile setting.
- [ ] Links inside PDF pages, to other pages and outside the book, with the same popups as EPUB links.
- [ ] Right-to-left and vertical writing in the reader.
- [x] Paged mode.
- [ ] Page turned by a click anywhere on either half of the screen, instead of only its outer thirds (DESIGN.md R83).
- [x] Scrolling mode.
- [ ] Skeuomorphic 3D scroll (parchment) mode.
- [ ] Skeuomorphic 3D book, sized after the physical edition.
- [x] Position and progress always visible.
- [x] Text size and line height, as profile settings.
- [x] Typographic settings: typeface (dyslexia typefaces included), letter, word and paragraph spacing, line length in characters, margins, alignment with hyphenation, colors.
- [x] Reader settings saved on the server.
- [x] Bookmarks: pages the user marks to come back to, each with an optional name, listed in a panel of their own and saved on the server for every device.
- [x] Bookmarks anchored like the position (unit, EPUB CFI and text quote), stored after the W3C Web Annotation model with the `bookmarking` motivation.
- [x] Position saved on the server and resumed on any device, offering a newer one another device saved.
- [x] Reading status, rating and visibility chosen from the reader and the document screen.
- [x] Named reader settings profiles, switched per device.
- [x] Profile choice and creation as a popup over the book, not a full-screen page.
- [x] Pages and scrolling shown visually in the profile form, instead of radio buttons.
- [ ] Footnotes shown on the page that cites them, cut from wherever the book keeps them.
- [ ] Footnote position as a profile setting: where the book keeps them, at the foot of the page, or in the left or right margin.
- [x] Footnote popup on hovering its reference, with the whole note up to a length capped with an ellipsis, as a profile setting.
- [x] The same popup on links to other parts of the book, as a profile setting.
- [x] The same popup on links to external sites, in lum's own style, as a profile setting.
- [ ] Previews on touch screens, which cannot point at a link without following it.
- [ ] How long a popup takes to lock, as a profile setting.
- [ ] Confirmation before following a link that leaves the lum instance, saying it leads to external content, as a profile setting.
- [x] An icon for each kind of popup (note, passage, site, email), so it is clear where it comes from.
- [x] Email links say they open the user's email program, not a new tab.
- [x] Mouse wheel turns pages in paged mode too, with its direction as a profile setting.
- [ ] How far a touchpad moves to turn a page (60 pixels by default), as a profile setting.
- [x] Rolling past the end of a chapter while scrolling opens the next one, after resting at its edge.
- [ ] How long the reader rests at a chapter's edge before rolling opens the next one (half a second by default), as a profile setting.
- [ ] Popup as a shared component, reused by the forum and annotations for the passages they cite.
- [x] Browser back button returns to where a link inside the book was followed from.
- [x] Warm night theme, as a palette of the reader.
- [ ] Pure black palette for OLED screens (DESIGN.md R68).
- [ ] Images dimmed or inverted in night palettes, as a setting of each book (DESIGN.md R68).
- [ ] Drop caps at the opening of chapters (DESIGN.md R69).
- [ ] Footer chosen by the reader: time left, chapter, position and the print edition's page (DESIGN.md R70).
- [ ] Go to a percentage of the book (DESIGN.md R70).
- [ ] Search inside the book, ignoring accents (DESIGN.md R101).
- [ ] Dictionary, Wikipedia and a translator offered on a selected word, beside the AI (DESIGN.md R73).
- [ ] Non-fiction reading mode (DESIGN.md R72).
- [ ] Reader profile suggested when a new book is opened, accepted or changed by the reader, as a user setting on by default (DESIGN.md R18).
- [ ] lum reopened on the last book, at its last page (DESIGN.md R19).
- [ ] Size and position of the reader's panels remembered (DESIGN.md R19).
- [x] A book opening from its cover on the shelf and closing back into it (DESIGN.md R50).
- [x] A book on the shelf opening a little when pointed at or focused (DESIGN.md R126).
- [x] A book opening from its own screen into the pages of the reader (DESIGN.md R126).
- [x] A book's cover on a shelf opening the reader, and its name the book's own screen (DESIGN.md R127).
- [x] The cover on the book's own screen opening a little when pointed at, and the reader when clicked (DESIGN.md R126, R127).
- [ ] Decide: the book's own text on the page seen as it opens a little on its shelf (DESIGN.md R126).
- [x] The book closing back into its cover when the reader is left (DESIGN.md R126).
- [ ] End-to-end tests of the interface on Firefox, as on Chromium.
- [ ] Typeface recommendation from the reader's measured speed.
- [ ] Print size test per profile, after MNREAD: the smallest size read at full speed sets the profile's size.
- [ ] Colors and spacing test.
- [ ] Reading speed from the tests, for the time left in the chapter and the book.
- [ ] Optional recall prompt at the end of a chapter.
- [ ] Spaced review of the reader's highlights.
- [ ] "Previously" summary when a book is reopened after a pause.
- [x] Reader option to hide every element of the interface (bars, buttons, progress, margin notes' markers), leaving only the book, brought back by a key, a click or a touch and never trapping keyboard or screen reader users (DESIGN.md R1, R22, R56, R89).
- [x] Whether the reader opens with the interface hidden, as a profile setting (DESIGN.md R10).
- [ ] Hiding the interface leaves the text where it is, without taking the room the bars had.
- [ ] Notes beside the page still shown while the interface is hidden.
- [ ] Focus mode: the interface hidden, and everything but the current paragraph dimmed.
- [ ] Line ruler, as an option.
- [ ] Line ruler shown only while its key is held (DESIGN.md R78).
- [ ] Read-aloud with the text highlighted as it is read, following EPUB Media Overlays.

### Book map and reading statistics

What the user read of a book and how long it took them, after KOReader's book map and reading statistics: never a goal, and theirs alone (DESIGN.md R1, R7, R71). Builds on what lum already keeps: the table of contents of the publication, the position saved as a Readium Locator, the progress and the dates of each reading (R94).

- [x] The time on each page of a book, counted in the book's own pages (1800 characters, each unit starting one, a page of a fixed layout being one), never the screen's, so the map holds across devices, profiles and text sizes (`POST /documents/{id}/reading/page-visits`, `GET /documents/{id}/reading/page-times`).
- [ ] Reading sessions: when each started and ended and the stretches it covered, leaving out the time away from the book (idle, hidden, asleep).
- [x] The longest time counted on one page and the shortest that counts as reading at all, KOReader's two minutes and five seconds.
- [ ] Those two limits as user settings, as KOReader has them.
- [x] One map per book: a reread adds its pages to the map of the whole reading.
- [ ] Each page read still knowing its session and its read-through (`ReadThrough`).
- [x] The time on each page only ever its user's, even when the reading is public, and deleted with the reading.
- [ ] Sessions and pages read exported with the reading.
- [ ] Recording sessions turned off, as a user setting on by default, and for everyone by the administrator (R10, R11).
- [ ] Sessions and stretches read offline in the desktop app kept on the computer and sent once the server is reachable. Needs the offline mode, above in Desktop and mobile apps.
- [x] Book map: every section of the table of contents, nested by its levels, along the length of the book, each part showing whether it was read, partly read or not.
- [x] How long was spent on each part shown on the map, and what was read today apart from before, by shape and not by color alone (R117).
- [x] The current position, bookmarks, highlights and notes on the book map, each part opening the reader there.
- [ ] Parts outside the book's main flow shown apart on the map.
- [ ] Book map of a book without a table of contents, by its units, and of a PDF by its pages and outline.
- [x] Book map opened from the reader, its button and the L key.
- [ ] Book map opened from the edges of the leaves at the reader's sides (R70), and from the book's own screen.
- [x] The book map as the book's table of contents annotated in pencil: a tick beside each section read and half a circle beside one partly read, the time spent written beside its page, the same in every theme, which changes only its material (R113, R114, R123).
- [x] Under each section a strip of its pages drawn in pencil, after KOReader's book map: a bar for each page read, taller the longer it took, hatched when read before and filled when read today, with the section's bookmarks, highlights and notes below it and a mark on the current page (R117).
- [x] Long books kept short: each slot of a strip holds several pages once a book passes a size, the parts not being read folded to one line and their strip, opened with a click, and the chapters of the open part with their strip on their own line.
- [x] The book map's key fixed at the top, under the title and how much was read, folded by default to a button that opens it, and each mark explained when pointed at or focused.
- [x] Book map heard and used from the keyboard as a list of sections, each saying whether it was read and for how long (R115).
- [ ] Statistics of a book: time read, days and sessions, the reader's own speed, and the time left in the chapter and the book from it, also offered to the footer (R70).
- [ ] Statistics of the library: time read per day, week, month and year and books finished, on a calendar of the days read that shares the date stamp's days (R94).
- [ ] A day's timeline: which books were read and when.
- [ ] Statistics answer only when asked: no goal, streak, reminder or comparison with other users (R71).
- [ ] Statistics summed and paged in the database, for a library of any size and years of sessions.
- [ ] Decide: importing KOReader's statistics, and keeping them in step with it beside the progress (R99).

### Desktop and mobile apps

- [x] Desktop app for Linux with Tauri 2, sharing the web interface.
- [ ] Desktop app for Windows, with an installer built with kita.
- [ ] Desktop app for macOS.
- [x] lum as the desktop app's sidecar: a local library with no server to set up.
- [x] Local mode for the sidecar: listening only on the computer, with no sign-up.
- [ ] Settings about other users left out of the interface in local mode.
- [ ] Android and iOS apps with Tauri 2, as clients.
- [x] Choosing among several saved servers in the desktop app.
- [x] EPUB and PDF files opened with the desktop app, into the local library.
- [x] Downloads placed through the system's dialog, and links to other sites in the browser, in the desktop app.
- [ ] Choosing which library receives the files opened with the desktop app.
- [ ] Choosing among several saved servers in the mobile apps.
- [ ] CORS for the origin of an app with the interface bundled, and further allowed origins as a setting.
- [ ] Choosing another server from the browser too.
- [ ] The interface bundled in the desktop app, so it opens without reaching the server.
- [ ] Offline mode in the desktop app: books kept on the computer, read and annotated without a connection.
- [ ] Reading positions, annotations and other changes made offline saved on the computer and sent on their own once the server is reachable again.
- [ ] Offline reading on mobile, once Readium LCP exists.
- [x] The desktop app as an AppImage, a `.deb` and a Nix package, built in CI and attached to each release.
- [ ] Signed packages of the desktop app.
- [ ] The desktop app on Flathub.
- [ ] Updates of the AppImage from inside the app.
- [ ] Builds and signing of the mobile apps in CI.

## Accessibility

### 1. Foundations and checks in CI

- [ ] WCAG 2.2 level AA across the whole interface, the reader included, with 2.1.3, 2.3.3, 2.4.13 and 1.4.8 of level AAA.
- [x] Playwright end-to-end tests in CI.
- [x] axe-core checks of every screen in CI, in each theme and with reduced motion, failing on any WCAG A or AA violation.
- [x] Svelte's accessibility warnings failing `npm run check`.
- [x] Landmarks (`header`, `nav`, `main`), one `h1` and a matching `<title>` on every screen.
- [x] "Skip to content" link on every screen, and "Skip to the book" in the reader.
- [x] Focus moved to the new screen's heading after every navigation.
- [x] Visible focus on every control: an outline of at least 2 CSS pixels contrasting 3:1, never hidden by a sticky header, a popup or the 3D book.
- [x] One polite and one assertive live region in the root layout, for every status and error message.
- [x] Form errors tied to their fields, with focus on the first.
- [x] Every accessible name a translated message, and the locale in the root's `lang`.
- [x] Decorative icons hidden from screen readers, and every icon-only button named.
- [x] Targets of at least 24 by 24 CSS pixels, 44 on touch screens.
- [x] Every action done by dragging also possible without dragging.
- [x] Interface usable at 400% zoom and 320 CSS pixels wide without scrolling sideways, outside the book.
- [x] Sign-in that accepts pasting and password managers.
- [x] Accessibility statement in the repository: target, known gaps and how to report.
- [x] Issue template for accessibility reports.

### 2. Keyboard

- [ ] Every action usable with the keyboard alone, with no trap, the profile chooser included.
- [x] Keyboard shortcuts across the interface, the reader included.
- [x] Cheat sheet of the keyboard shortcuts, opened with `?`.
- [x] Decide: the default shortcut map (lum's own, in ARCHITECTURE.md, with calibre's viewer keys as an alternative the user can choose).
- [ ] calibre's viewer keys offered in the settings as an alternative map, which the user's own changes still override.
- [x] Single-character shortcuts turned off as a user setting (on by default).
- [x] Every shortcut remappable, as a user setting.
- [x] Shortcuts changed in a dialog of their own, out of the way of the other settings.
- [x] Shortcuts declared with `aria-keyshortcuts` on their controls and shown in their tooltips.
- [x] Keys pressed inside the book's frame passed on to the page, so shortcuts work wherever focus is.
- [x] Roving focus with the arrow keys in the documents grid and the shelves.
- [x] Rating stars as an APG radio group.
- [x] Focus returned to the control that opened a dialog, popup or panel when it closes.
- [x] Keyboard flows (sign in, upload, find, read) tested in Playwright.

### 3. Themes and motion

Items marked _with the theme_ wait for lum's own theme and its design guide.

- [x] Motion as a user setting: follow the system (default), reduce, or full.
- [x] Reduced motion: instant page turns, and no transition or animation anywhere in the interface.
- [ ] Reduced motion, with the theme: a still 3D book, the 3D scroll as plain scrolling, and festive decorations still.
- [ ] Festive themes, with the theme: no flashing above three times a second, and any animation longer than five seconds pausable.
- [x] Contrast test over every theme's color pairs (4.5:1 for text, 3:1 for controls and focus), light, dark and the reader's palettes.
- [ ] Contrast test over the festive themes' color pairs, with the theme.
- [ ] Skeuomorphic states and boundaries shown by color, border or icon as well as by depth, with the theme.
- [x] `forced-colors` support: system colors, no textures or shadows, borders and focus kept.
- [x] `prefers-color-scheme` choosing light or dark until the user picks one.
- [x] Light, dark or the device's scheme as a user setting, in Settings and in the top bar (DESIGN.md R20).
- [ ] High-contrast theme, chosen by `prefers-contrast: more`, with the theme.
- [x] Opaque panels under `prefers-reduced-transparency`.
- [ ] Book's own animations and transitions stopped in the frame under reduced motion.

### 4. Screen readers in the reader

- [x] Book semantics kept through the API's cleaning (`lang`, `dir`, `alt`, headings, lists, tables, MathML, `role`, `aria-*`, `epub:type`), held by tests.
- [x] DPUB-ARIA roles added in the frame where a book has only `epub:type`.
- [x] `lang` and `dir` set on a unit from the publication when the unit has none.
- [x] Page shown and position saved following focus and the selection inside the book.
- [x] Page turns announced in the live region, as a profile setting (on by default).
- [x] Highlights announced with their group when reached, and `j` / `k` to move between annotations.
- [x] Margin notes reachable by keyboard in the order of their passages.
- [x] Highlighting and notes from a keyboard selection.
- [x] Keyboard flows of highlighting and writing a note tested in Playwright.
- [x] Link previews opened on keyboard focus, locked by a key, closed with `Escape`.
- [x] Notice on the document screen when a PDF has no text to read.
- [ ] `j` and `k` reaching the annotations of the chapters before and after the one shown.
- [ ] Reader tried before each release with NVDA, JAWS, VoiceOver (macOS and iOS), TalkBack and Orca, following a checklist in the `release` skill.

### 5. The books' own accessibility

- [x] EPUB accessibility metadata (`accessMode`, `accessModeSufficient`, `accessibilityFeature`, `accessibilityHazard`, `accessibilitySummary`, `dcterms:conformsTo` and its certifier) read on upload and stored on the `Manifestation`.
- [x] Accessibility section on the document screen, after the W3C Accessibility Metadata Display Guide 2.1.
- [x] Filters on the documents screen by ways of reading and by hazards.
- [ ] Accessibility metadata in the OPDS feed.
- [ ] Accessibility metadata read from the files uploaded before lum read it.
- [x] Reader settings that may reveal a disability kept private to their user and never sent to external sources.

## Performance

- [ ] Benchmark in CI: the main screens (sign in, documents, a document, the reader turning pages) loaded and used in Chromium with the CPU throttled and a slow network, measuring load (LCP), responsiveness (INP and long tasks), layout shifts (CLS), the JavaScript and CSS shipped and memory, failing a pull request that passes a limit or worsens beyond a margin.
- [ ] Profiles of the slowest devices in the benchmark: an old low-end Android phone, the browser of an E Ink reader and a low-end laptop, each with its CPU slowdown, screen and network.
- [ ] Decide: the benchmark's limits and margins, per profile.
- [ ] Budget for the size of the interface's JavaScript, CSS and fonts, checked in CI.
- [ ] Rich textures and shadows costing about the same as the plain version, measured by the benchmark against the plain theme.

## AI

- [ ] Ask an AI about a selected passage (what it means, where the author drew it from…), from the reader.
- [ ] The selected passage sent with its surroundings (paragraph, chapter, summary so far) as the question's context.
- [ ] Vector index for search questions ("where did this character appear before?", "which books deal with this?"), built per book on demand (when it is opened or first asked about), never for the whole library at once.
- [x] Decide: vector index built ahead of time, or the passage and its surroundings sent as context.
- [x] Decide: AI built into lum or a plugin (built in, with providers behind a contract).
- [ ] AI providers through charm's fantasy library.
- [ ] Instance providers, set by the administrator and offered to every user.
- [ ] Personal providers, set by each user for themselves.
- [ ] Instance setting to turn personal providers off.

## Forum

- [ ] Forum built into lum ("where do I find this book?", "can someone explain this passage?").
- [ ] Instance setting to turn the forum off at any time.
- [ ] Forum posts moderated through modlet, like public annotations.

## Plugins

- [ ] Plugin layer, so anyone can extend lum.
- [x] Decide: plugin language and sandbox (WebAssembly, run by wazero or Extism, so plugins are written in any language and reach only what lum hands them).
- [ ] Plugins as `.wasm` files dropped into a plugins directory, the same file on every platform.
- [ ] Host functions lum offers plugins, each one an explicit capability.
- [ ] Decide: what plugins may hook into (reader tools, access rules such as books open only to the students of a course, AI providers…).
