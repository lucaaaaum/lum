---
paths:
  - "ent/schema/**/*"
  - "internal/domain/**/*"
  - "internal/infra/documents/**/*"
  - "internal/application/**/*"
---

# International standards

**Project rule: prefer international standards over ad-hoc designs.** Before modeling a field, an identifier, a vocabulary or an API behavior, check whether a standard below already covers it, and follow it. Store the standard's codes and values (not localized labels) and let the frontend translate them. When adopting a new standard, add it to this list.

Status: **adopted** means the codebase already follows it. **planned** means it is the standard to use when that part of the system is built or the field is touched next.

### Bibliographic models and metadata

| Standard | Status | What it is and how it applies |
|---|---|---|
| **FRBR** (IFLA, 1998) | adopted | Conceptual model of bibliographic records: Work (abstract creation) → Expression (a specific text, such as a translation) → Manifestation (a publication/edition) → Item (a single copy). Our entities map to Work, Expression, Manifestation and Document (= Item). |
| **IFLA LRM** (Library Reference Model, 2017) | adopted | Successor to FRBR that consolidates FRBR, FRAD (authority data) and FRSAD (subject data). It keeps Work/Expression/Manifestation/Item and adds Agent (Person / Collective Agent), Nomen, Place and Time-span. Our `Agent` (with `kind`) corresponds to LRM's Agent and its Person / Collective Agent subclasses. Consult it when modeling agents, places or dates. |
| **MARC 21** (Library of Congress; record format ISO 2709) | reference | The machine-readable cataloging format used by libraries worldwide. Relevant when importing from or exporting to library catalogs (Z39.50/SRU, OCLC). |
| **MARC Code List for Relators** (Library of Congress) | adopted | Controlled vocabulary of ~270 three-letter codes for a person's role in a resource (`aut` author, `trl` translator, `edt` editor, `ill` illustrator, `ctb` contributor, `oth` other…). It is the source of the `role` enums on the `*Contribution` entities (the full term is in snake_case, the code is in a comment). EPUB and Dublin Core use the same codes. |
| **RDA** (Resource Description and Access) | adopted | The cataloging rules that replaced AACR2, built on FRBR/LRM. They define *how* to transcribe titles, statements of responsibility, edition statements and so on. Consult them for title, subtitle and edition-statement semantics. |
| **BIBFRAME** (Library of Congress) | adopted | Linked-data (RDF) successor to MARC, with a Work → Instance → Item model. A likely export format if lum ever publishes linked data. Its agent classes (Person, Family, Organization, Meeting, Jurisdiction) are the values of `Agent.kind`. Its `bf:Contribution` (agent + role from MARC relators) is the same pattern as our `*Contribution` entities. |
| **Dublin Core** (ISO 15836; DCMI Metadata Terms) | adopted | 15 core elements (title, creator, contributor, publisher, date, language, identifier, subject, description, format, type, rights, source, relation, coverage), plus the extended DCMI terms. EPUB's package metadata is Dublin Core; the EPUB extractor reads it into `documents.Metadata`. |
| **ONIX for Books** (EDItEUR) | reference | XML standard publishers and retailers use to exchange product metadata (titles, contributors, prices, territories). It has its own code lists (e.g. List 17 for contributor roles, which map to MARC relators). Relevant if lum imports publisher or retailer feeds. |
| **schema.org** (`Book`, `CreativeWork`, `Person`) | planned | Vocabulary for structured data on web pages (JSON-LD). Its `Book` type has `workExample` / `exampleOfWork`, mirroring Work ↔ Manifestation. Use it for the frontend's embedded metadata. |

### Identifiers

| Standard | Status | What it is and how it applies |
|---|---|---|
| **UUID** (RFC 9562) | adopted | 128-bit identifiers. All primary keys are UUIDv7, which is time-ordered and therefore index-friendly. Use `uuid.NewV7()`. |
| **ISBN** (ISO 2108) | adopted | International Standard Book Number. It identifies a **Manifestation** (and each format separately: hardcover, paperback and EPUB get different ISBNs), never a Work. It has 13 digits since 2007 (prefix 978/979, check digit computed mod 10 with weights 1 and 3). Legacy ISBN-10 uses a mod-11 check digit, where `X` means 10. A `ManifestationIdentifier` hook validates the check digit and normalizes to ISBN-13 without hyphens (ISBN-10 is converted), so the unique index catches the same ISBN typed differently. The rule is `identifiers.NormalizeISBN` (`internal/domain/identifiers`); queries call it too. |
| **GTIN / EAN-13** (GS1) | reference | Retail barcode standard. An ISBN-13 *is* a GTIN-13 with prefix 978/979, so a scanned book barcode is the ISBN. |
| **ISSN** (ISO 3297) | adopted | Identifies serials (magazines, journals, series). It uses 8 digits with a mod-11 check digit. Relevant if series or periodicals are modeled. Validated and normalized to `NNNN-NNNC` by the `ManifestationIdentifier` hook, through `identifiers.NormalizeISSN`. |
| **ISNI** (ISO 27729) | planned | International Standard Name Identifier, 16 digits, for public identities of persons and organizations. It is the standard identifier for an **Agent**, publishers included. |
| **ORCID** | reference | ISNI-compatible identifier for researchers and authors of scholarly works. |
| **VIAF** (OCLC) | reference | Virtual International Authority File, which clusters national library authority records for a person or work. Useful to deduplicate Agents. |
| **ISTC** (ISO 21047) | reference | International Standard Text Code, designed to identify textual **Works**. Adoption is low, so in practice Works are identified by catalog IDs (OCLC Work ID, Open Library work ID, Wikidata QID). |
| **DOI** (ISO 26324) | reference | Digital Object Identifier, a persistent identifier for scholarly articles, books and chapters. Store it as a `ManifestationIdentifier` when present. |

`ManifestationIdentifier.scheme` is the `identifiers.Scheme` enum: standard schemes (`isbn`, `issn`, `doi`, `lccn`, `oclc`) and provider-specific IDs (`asin`, `google_books`, `open_library`, `goodreads`). Add new schemes to it rather than storing free text, and give a scheme with a standard form its rule in `Scheme.Normalize`.

### Languages, places, dates and text

| Standard | Status | What it is and how it applies |
|---|---|---|
| **BCP 47** (RFC 5646) | adopted | Language tags such as `pt-BR`, `en`, `zh-Hant` and `sr-Latn`, combining the language (ISO 639), the script (ISO 15924) and the region (ISO 3166 / UN M.49). It is the format for `Manifestation.language`, `Work.original_language` and any user locale. EPUB, HTML and HTTP `Accept-Language` all use it. Language fields are plain strings, not a table, because tags are compositional. `validateLanguageTag` (in `ent/schema/language.go`) accepts only canonical tags, so canonicalize input with `golang.org/x/text/language` before saving. Use `und` for an undetermined language. |
| **ISO 639** (639-1 two-letter, 639-2 and 639-3 three-letter) | reference | Language codes, the base subtags of BCP 47. Note that MARC uses ISO 639-2/B (bibliographic, e.g. `ger`, `fre`), while BCP 47 uses 639-1 when one exists (`de`, `fr`). Convert when importing MARC data. |
| **ISO 15924** | reference | Four-letter script codes (`Latn`, `Cyrl`, `Hans`, `Hant`, `Arab`). Relevant for transliterated titles and names. |
| **ISO 3166-1** | adopted | Country codes: alpha-2 (`BR`), alpha-3 (`BRA`) and numeric. The `Country` entity is keyed by alpha-2. Any other country field should reference `Country` as well. |
| **ISO 8601** | planned | Date and time format (`2026-10-19`, `2026-10-19T14:30:00Z`). Use it in every serialized date. Bibliographic dates are often partial (just a year), and ISO 8601 allows reduced precision (`1954`, `1954-07`). |
| **EDTF** (Extended Date/Time Format; ISO 8601-2) | adopted | An ISO 8601 extension for uncertain and approximate dates: `1564?` (uncertain), `1564~` (approximate), `156X` (unspecified digit), intervals such as `1564/1616`. It fits historical persons' birth and death dates and old publication dates better than `time.Time`. Validated by `validateEDTF` using `github.com/sfomuseum/go-edtf` (levels 0–2). Declared with `EDTFDateMixin`, which also maintains a sortable `<name>_sort` column. |
| **RFC 3339** | adopted | The ISO 8601 profile for internet timestamps. Use it for API timestamps (`created_at`, `updated_at`). |
| **Unicode / UTF-8** (RFC 3629) | adopted | All text is UTF-8. |
| **Unicode Normalization** (UAX #15) | planned | Normalize stored and searched text to NFC so that a precomposed character (`é`) and its decomposed form (`e` + combining accent) compare as equal. Search keys can additionally fold case and diacritics. |
| **Unicode Collation Algorithm** (UTS #10) and **CLDR** | planned | Locale-aware sorting of titles and names. Byte order sorts `Á` after `Z`. Use `golang.org/x/text/collate` rather than plain string comparison. |

### File formats and reading

| Standard | Status | What it is and how it applies |
|---|---|---|
| **EPUB 3** (W3C Recommendation EPUB 3.3; EPUB 3.0.1 is ISO/IEC 23736) | adopted | The open e-book format: a ZIP archive containing XHTML/CSS content, a package document (OPF) with Dublin Core metadata, a spine (reading order) and a navigation document. Metadata such as `dc:creator` plus a `role` refinement using MARC relators maps directly onto our model. |
| **CSS Cascade Layers** (W3C, CSS Cascading and Inheritance Level 5) | adopted | `@layer` orders whole groups of style rules regardless of selector specificity. The publisher's styles of every unit the reader shows go into the `publisher` layer, below the reader's settings, so the user's choices always win without overriding each publisher selector. |
| **EPUB CFI** (Canonical Fragment Identifier) | adopted | Standard syntax for pointing at a location inside an EPUB (e.g. `epubcfi(/6/4!/4/10/2:3)`). A reading's position keeps the path within its unit, from the document's root, beside the unit and a text quote; a bookmark keeps the same, and a highlight a CFI range. |
| **EPUB Accessibility 1.1** (with WCAG 2.x) | reference | Accessibility conformance and metadata for EPUBs (`schema:accessMode`, `accessibilityFeature`…). Surface this metadata to users who need it. |
| **PDF** (ISO 32000-2) and **PDF/A** (ISO 19005) | adopted | The PDF format, which the reader reads page by page (`internal/infra/documents/pdf`). PDF/A is its archival subset with embedded fonts and no external dependencies. Document metadata lives in the info dictionary and in XMP. |
| **XMP** (ISO 16684) | reference | Extensible Metadata Platform, the RDF-based metadata embedded in PDFs and images. It carries Dublin Core fields, so the same import mapping applies. |
| **IANA Media Types** (RFC 6838) | adopted | Identify a Document's format by media type (`application/epub+zip`, `application/pdf`) rather than by file extension. Detect it from the file's contents (`mimetype` on upload); it is stored in `File.media_type`. |
| **W3C Web Annotation Data Model** | adopted | Standard JSON-LD model for annotations: a body (a note) plus a target (a resource plus a selector, which can be an EPUB CFI or a text quote). `Annotation` follows its terms (motivation, body, target, TextQuoteSelector's exact, prefix and suffix), and `AnnotationCollection` its Annotation Collection; the API answers plain JSON, and JSON-LD is the format to export them in. |
| **CommonMark** and **GitHub Flavored Markdown** (`text/markdown`, RFC 7763) | adopted | The syntax of the notes on highlights, stored as written and drawn by the interface. |
| **Readium LCP** (Licensed Content Protection; ISO/IEC 23078) | planned | The open DRM for EPUB and PDF, read by Thorium and other LCP readers. lum will only produce LCP-protected downloads: obtaining the EDRLab production certificate and setting up the readers is the instance administrator's responsibility, never lum's. |
| **OPDS** (Open Publication Distribution System; 1.2 is Atom/XML, 2.0 is JSON) | planned | Catalog feed format that e-reader apps (KOReader, Thorium, Moon+ Reader…) use to browse and download books from a library server. Exposing an OPDS feed makes lum usable from existing readers. |

### Subject classification

| Standard | Status | What it is and how it applies |
|---|---|---|
| **Thema** (EDItEUR) | planned | International, multilingual subject classification for the book trade. It is the preferred scheme for genres and subjects. |
| **UDC** (Universal Decimal Classification, CDU in Portuguese) | reference | Library classification widely used in Europe and Brazil. |
| **DDC** (Dewey Decimal Classification, OCLC) | reference | The most widely used library classification. It is proprietary and licensed by OCLC, so store the codes only if imported. |
| **LCC** (Library of Congress Classification) | reference | Classification used by US academic libraries. |
| **BISAC** (BISG) | reference | US/North American book-trade subject codes. Thema has official mappings to it. |

### Web API

| Standard | Status | What it is and how it applies |
|---|---|---|
| **HTTP Semantics** (RFC 9110) | adopted | Methods, status codes, conditional requests (`ETag`, `If-Match`) and content negotiation. Use correct status codes and conditional requests for concurrent edits. |
| **OpenAPI 3.1** and **JSON Schema** (2020-12) | adopted | Huma generates the OpenAPI document and JSON Schemas from the Go handler types. Keep request and response structs well documented, because they *are* the API spec. |
| **Problem Details for HTTP APIs** (RFC 9457) | adopted | Standard error body (`application/problem+json` with `type`, `title`, `status`, `detail`). Huma emits it by default, so return Huma errors (`huma.Error404NotFound`…) rather than custom error shapes. |
| **Bearer Token Usage** (RFC 6750) | adopted | How the JWT travels: `Authorization: Bearer <token>`, with a `WWW-Authenticate: Bearer realm="lum"` challenge on every `401` (plus `error="invalid_token"` when a token was sent but refused). |
| **OAuth 2.0** (RFC 6749) and **OpenID Connect** | planned | The authorization and authentication standards for the multi-user system. OIDC also enables login through external identity providers. |
| **PRECIS** (RFC 8264; profiles RFC 8265 and RFC 8266) | adopted | Framework for preparing and comparing internationalized strings. `UsernameCaseMapped` normalizes `User.username`, `Nickname` normalizes `User.name`, and `OpaqueString` is the profile to normalize passwords before hashing. Implemented by `golang.org/x/text/secure/precis`. |
| **Argon2** (RFC 9106) and the **PHC string format** | planned | Argon2id is the password hashing function (memory-hard, OWASP's first choice; bcrypt truncates at 72 bytes). Hashes are stored as `$argon2id$v=19$m=…,t=…,p=…$salt$hash`, so the cost can be raised later. |
| **NIST SP 800-63B** (Digital Identity Guidelines, Authentication) | planned | Password policy: length over composition rules, a 15-character minimum for single-factor passwords, at least 64 accepted, Unicode normalization before hashing. Checking against breached-password lists is planned. |
| **WebAuthn** (W3C) / **FIDO2** passkeys | planned | Phishing-resistant login. It would be another credential entity next to `UserPassword`. |
