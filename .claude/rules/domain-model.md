---
paths:
  - "ent/schema/**/*"
  - "internal/domain/**/*"
  - "internal/application/**/*"
  - "internal/infra/documents/**/*"
---

# Domain model (FRBR-based)

The catalog follows the library model FRBR (*Functional Requirements for Bibliographic Records*):

- **Work**: the abstract creation (*Dom Casmurro*).
- **Expression**: one specific realization of a Work. Examples are Machado's original Portuguese text, a particular English translation, an abridgement or an audiobook narration. Translation-level data lives here: the language, the translated title, and the translator, abridger and narrator. Because of that, a translation reprinted by several publishers is recorded once and reused.
- **Manifestation**: a concrete publication or edition, such as a given publisher's 2019 paperback. It holds the publication date, format and identifiers such as the ISBN. Publishers are Agents linked through the `publisher` role (MARC `pbl`) on `ManifestationContribution`, so self-publishing (a person as publisher) needs nothing special. Places of publication belong to each publisher contribution, not to the Manifestation, as in RDA: "London: Penguin; New York: Viking" is two contributions with one country each, and "Oxford; New York: Oxford University Press" is one contribution with two countries.
- **Document**: the actual file (PDF, EPUB…). It stands in for FRBR's "Item" and is deliberately agnostic: a user-created PDF has no Manifestation, so the edge is optional. A Document embodies at most one Manifestation, even when its file lists several ISBNs. `original_filename` keeps the name the file was uploaded with (immutable, optional); it lives on the Document, not on the File, because a shared File would otherwise carry another user's file name.
- **File**: the stored bytes behind a Document, with `size`, `media_type` (IANA, detected from the contents) and a unique `sha256` digest. Identical uploads share one File, so a Document holds the user-facing data (`description`, owner, Manifestation) and a File holds only the content. `path` is relative to the storage root and slash-separated. Every upload is first stored as `uncataloged/<UUIDv7>.<ext>`, and moved into the library layout once cataloged (see `.claude/rules/documents.md`). When several Documents share a File (two users adding the same bytes by accident), the others only reference it; the digest stays fixed and checks integrity. The storage backend (local disk, S3…) is instance configuration, never a column.

Relations:

```
Work ─1:N─ Expression ─N:N─ Manifestation
Agent ─1:N─ WorkContribution ─N:1─ Work
Agent ─1:N─ ExpressionContribution ─N:1─ Expression
Agent ─1:N─ ManifestationContribution ─N:1─ Manifestation
Manifestation ─1:N─ ManifestationIdentifier   (unique on scheme + identifier, e.g. ISBN)
Manifestation ─1:N─ Document                  (optional on the Document side)
File ─1:N─ Document                           (required on the Document side)
Agent ─N:N─ Country                          (nationalities)
Agent ─N:N─ Country                          (residence_countries)
Agent ─N:1─ Country                          (begin_country, end_country)
Agent ─1:N─ AgentRelation ─N:1─ Agent           (source → target, typed)
Agent ─1:N─ AgentName                         (variant names)
Work ─N:1─ Country                            (origin_country)
ManifestationContribution ─N:N─ Country       (publication_countries; publisher role only)
User ─1:N─ Document                         (owner; optional on the Document side)
User ─1:1─ UserPassword
User ─1:1─ UserSettings
User ─1:N─ Reading ─N:1─ Document            (one per user and Document)
User ─1:N─ Annotation ─N:1─ Document         (any number per user and Document; or a RemovedDocument in its place)
User ─1:N─ AnnotationCollection ─1:N─ Annotation   (optional on the Annotation side)
User ─1:N─ ReaderProfile
User ─1:N─ Shelf ─1:N─ ShelfEntry ─N:1─ Document   (a Shelf without owner is the instance's)
```

- An Expression realizes exactly one Work. Expression ↔ Manifestation is N:N because one edition can embody several expressions (omnibus or collected editions) and one expression is published in many editions.
- `Agent` (IFLA LRM) is anyone responsible for a work, expression or manifestation. `kind` follows the BIBFRAME agent classes: `person`, `family`, `organization`, `meeting` (a conference credited as author, as in proceedings) and `jurisdiction` (a government, as the author of a law). Everything but `person` is an LRM "collective agent"; `organization` and `jurisdiction` map to MARC field 110, `meeting` to 111. Fields are kind-neutral, following LRM and MusicBrainz: `begin_date` / `end_date` (birth and death, or founding and dissolution), `begin_country` / `end_country`, and `description` (a biography or a history). Country relations are all optional and can be multi-valued where reality is: `nationalities` (citizenship, or the country an organization is associated with) and `residence_countries` (where a person lived, or an organization's headquarters; RDA "place of residence, etc.", not a "current" country, which would go stale). International organizations simply have no nationality.
- `gender` is optional and only meaningful for `kind = person`. It follows ISO/IEC 5218: `male` (1) and `female` (2); not known (0) is unset, and not applicable (9) is any non-person kind. The frontend uses it to inflect labels such as "irmão" / "irmã"; it must fall back to neutral wording when unset.
- `AgentRelation` links two Agents, read as "<source> <type> <target>". Bibliographic and institutional types come from the RDA Registry agent elements (pseudonyms via `alternate_identity_of`, imprints via `hierarchical_subordinate_of`, `predecessor_of`, `member_of`, `employee_of`, `founder_of`, `related_to`). Kinship comes from GEDCOM X (`parent_of`, `spouse_of`) plus an explicit `sibling_of`, because the shared parents are usually not cataloged. Integrity: an agent cannot relate to itself (CHECK `source_id <> target_id`); symmetric types are stored once in canonical order (the hook swaps source and target so `source_id < target_id`, and a CHECK enforces it), so "B sibling_of A" after "A sibling_of B" is rejected by the unique index; for directed types the hook rejects the reverse ("A parent_of B" when "B parent_of A" exists). Longer cycles (A parent_of B parent_of C parent_of A) are not checked. Source, target and type are immutable. Query symmetric types in both directions. Optional EDTF `begin_date` / `end_date` cover marriages and memberships.
- Names and titles follow RDA / MARC 21 elements:
  - `Agent`: `name` (preferred name, natural order), `sort_name` (inverted, "Tolkien, J. R. R.", MARC 100 $a), `fuller_name` (MARC 100 $q).
  - `AgentName`: variant names (MARC 4XX) with an optional BCP 47 language tag that also expresses transliteration (`ru-Latn`). Pseudonyms are separate Agents linked by `alternate_identity_of`, not variant names.
  - `Work`: `title` (preferred title, MARC 130/240) and `sort_title`. `Expression`: `title` (e.g. a translated title) and `sort_title`.
  - `Manifestation`: the title page (MARC 245) as `title` ($a), `subtitle` ($b), `part_number` ($n), `part_name` ($p), plus `sort_title` and `edition_statement` (MARC 250).
  - `sort_title` / `sort_name` hold the form without leading articles or in inverted order; when unset, sort by `title` / `name`.
  - Contributions carry `credited_as` (the name as printed, RDA statement of responsibility) and `position` (credit order, ONIX SequenceNumber).
- Agents with no contributions are legitimate (relatives, and later the subjects of works). Orphan cleanup must therefore consider contributions, relations and any future subject links, not contributions alone.
- Every kind of contributor is an Agent. A role attaches to the level it affects:
  - **Work**: creating the content. Roles: author, adapter, and illustrator, artist or colorist when the images are part of the creation (comics, picture books).
  - **Expression**: realizing a specific text. Roles: translator, editor of the text, abridger, annotator, narrator.
  - **Manifestation**: producing one edition. Roles: publisher, preface, introduction and afterword writers, compiler, cover and book designer, and illustrator of that edition only.
- `role` enums (`catalog.WorkRole`, `catalog.ExpressionRole`, `catalog.ManifestationRole` in `internal/domain/catalog`) follow the Library of Congress **MARC Code List for Relators**: the full term in snake_case, with the MARC code in a comment. Add new roles from that list. Use `contributor` (ctb) when the role is unknown and `other` (oth) for a known role that is not in the list.
- `role_description` is free text for detail, mainly with `other`. It defaults to `""` instead of being nullable because it is part of the unique index `(agent_id, <target>_id, role, role_description, relator_code)`, and NULLs would bypass that uniqueness.
- Cataloging turns each role a file declares into a contribution:
  - `internal/domain/catalog` holds the full MARC relator list in memory (`IsRelatorCode`, `ParseRelator`, which also reads terms and withdrawn codes), maps each role to its code (`WorkRole.RelatorCode`…) and places each code with `CreditFor`, which applies the two rules below.
  - Codes whose level the code alone cannot tell (`ill`, `art`, `pht`, `clr`, `ctb` and `oth`) go to the Work when the file lists the agent as a Dublin Core `creator`, and to the Manifestation when it lists them as a `contributor`.
  - `edt` goes to the Expression (`editor`) when the file lists any author, and to the Manifestation as `editor_of_compilation` (edc) when it lists none, because files mark an anthology's compiler as `edt`.
  - A valid MARC code that is not a role of the level becomes `contributor`, at the level given by the creator/contributor rule, with the code kept in `relator_code`. `relator_code` is a column of every `*Contribution`, validated against the in-memory list, set only for such codes, defaulting to `""` and part of the unique index, so two unknown codes of one agent do not collide. `role_description` stays free text for people, never filled from files.
- `Country` is reference data from ISO 3166-1, and its primary key is the alpha-2 code (`BR`) rather than a UUID. An agent's nationalities are an N:N edge to it, which covers multiple citizenship. Every other country-valued attribute is an edge to `Country` too, never a string. Localized country names and demonyms ("brasileiro") are not stored; they come from CLDR on the frontend. The table needs seeding (no seed mechanism exists yet).
