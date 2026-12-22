---
paths:
  - "internal/infra/config/**/*"
  - "internal/application/system/**/*"
  - "cmd/lum/main.go"
  - "lum.example.toml"
  - ".env.example"
  - "nix/modules/**/*"
  - "ent/schema/systemsettings.go"
  - "ent/schema/usersettings.go"
---

# Configuration

The API reads its settings from a TOML file and from environment variables, through `config.Load()` in `internal/infra/config`, with precedence default < file < environment. The file is the one `LUM_CONFIG_FILE` names (an error if it is missing), else the first that exists of `./lum.toml`, `$XDG_CONFIG_HOME/lum/lum.toml`, `~/.config/lum/lum.toml` and `/etc/lum/lum.toml`; without one, lum runs on defaults and the environment. Only that one file is read, never several merged. Its keys are grouped in tables by subject (`lum.example.toml` lists them all), an unknown key or a value of the wrong TOML type is an error, an empty `metadata.sources` turns lookups off, and relative paths in it are read against the file's own directory, while those in the environment stay relative to the working directory. A secret set in the environment, in either form, replaces both forms in the file.

The settings that need no restart (`instance.name`, `auth.registration`, `auth.user_visibility`, `documents.download`, `reading.visibility`, `annotations.visibility`, `library.layout`, `library.template`, `metadata.sources`, `reader.fetch_ahead` and `reader.fetch_behind`, the `system.Keys`) can also be changed by the administrator through `PATCH /system/settings`, which saves them in the single `SystemSettings` row (primary key `uuid.Nil`, so a second row cannot exist). Their precedence is default < saved by the administrator < file < environment: `config.Load` reports in `Config.Given` the file keys the file or the environment set, `main` turns them into `system.Configured.Locked`, and a locked setting cannot be changed through the API (`409`, the whole change refused). `GET /system/settings` shows every one as `{"value": …, "locked": …}`, grouped as in the file; `PATCH` takes bare values in the same groups. `GET /system/settings/public` shows any signed-in user only the settings every user may see, `auth.user_visibility`, `documents.download`, `reading.visibility`, `annotations.visibility` and the `reader` limits, as bare values in the same groups (`system.PublicFromSettings`); add a setting there only if every user may see it. Every request and job reads them through `system.Current` in its unit of work, so a change applies at once, and handlers and workers receive `system.Configured`, never the values themselves. A value saved for a setting the configuration later locks stays in the row, unused.

| Variable | File key | Default | Meaning |
|---|---|---|---|
| `LUM_JWT_SECRET` / `LUM_JWT_SECRET_FILE` | `auth.jwt_secret` / `auth.jwt_secret_file` | none, required | HS256 signing secret, at least 32 bytes. The `_FILE` form reads it from a file (Docker secrets, systemd `LoadCredential=`, agenix/sops-nix); setting both is an error. |
| `LUM_INSTANCE_NAME` | `instance.name` | `lum` | What clients show for this lum, such as the name of the library that runs it. Trimmed; never blank, at most 100 characters. |
| `LUM_ADDR` | `server.addr` | `:8080` | Listen address. |
| `LUM_DB_PATH` | `database.path` | `lum.db` | SQLite database file. The `foreign_keys` pragma is always on and is not configurable. |
| `LUM_DATA_DIR` | `storage.data_dir` | `data` | Root directory of the local file storage. Every `File.path` is relative to it. |
| `LUM_JWT_TTL` | `auth.jwt_ttl` | `24h` | Token lifetime, in Go duration syntax. |
| `LUM_LOG_LEVEL` | `log_level` | `info` | `debug`, `info`, `warn`, `error` or `fatal`. |
| `LUM_MAX_UPLOAD_SIZE` | `server.max_upload_size` | `536870912` (512 MiB) | Largest request body `POST /documents` accepts, in bytes. Bigger uploads get `413`. |
| `LUM_METADATA_SOURCES` | `metadata.sources` | `openlibrary` | External catalogs that fill in what a file leaves out, comma-separated, in order of preference. Only `openlibrary` exists so far; `none` turns lookups off. |
| `LUM_REGISTRATION` | `auth.registration` | `closed` | Who may create an account once the administrator's, always the first one, exists: `closed` leaves it to the administrator (`POST /users`), `open` lets anyone register. |
| `LUM_USER_VISIBILITY` | `auth.user_visibility` | `user_choice` | Whether users see one another's accounts: `public`, `private`, or `user_choice`, where each user decides and accounts are private until they do. Users always see their own, and the administrator sees them all. |
| `LUM_DOCUMENT_DOWNLOAD` | `documents.download` | `owner_choice` | Whether users who see a Document may download its whole file: `allowed`, `forbidden`, or `owner_choice`, where each Document's `downloadable` decides. The owner always may; the administrator gets no exception. |
| `LUM_READING_VISIBILITY` | `reading.visibility` | `user_choice` | Whether users see one another's readings (status, rating and progress) of the Documents they see: `user_choice`, where each Reading's `visibility` decides, or `private`, which keeps every reading to its reader. Never the position, the passage or the dates. |
| `LUM_ANNOTATION_VISIBILITY` | `annotations.visibility` | `user_choice` | Whether users see one another's highlights and notes on the Documents they see: `user_choice`, where each Annotation's `visibility` decides, or `private`, which keeps every one to who made it and lets no new one be public. Bookmarks are always private. |
| `LUM_LIBRARY_LAYOUT` | `library.layout` | `organized` | Where stored files go: `organized` files a cataloged one as `Author/Work/Title (language, publisher, year).ext` and moves it when the catalog changes its place, `fixed` places it once and never moves it, `flat` keeps every file under `uncataloged/`. |
| `LUM_LIBRARY_TEMPLATE` | `library.template` | `{author}/{work}/{title}. {part} ({language}, {publisher}, {year})` | Where the layout places a cataloged file: directories and a file name separated by `/`, mixing text with the fields `{author}`, `{authors}`, `{work}`, `{title}`, `{subtitle}`, `{part}`, `{language}`, `{publisher}`, `{year}`, `{isbn}` and `{translator}`. Text around a field the edition lacks is dropped with it. Files already stored move to the new template on the next start, or at once when the administrator changes it. |
| `LUM_READER_FETCH_AHEAD` | `reader.fetch_ahead` | `10` | How many pages forward the reader may fetch beyond the one shown (a page is a screen when scrolling), 0 or more; there is no upper bound, though large numbers slow books down. Each user may fetch less, never more. |
| `LUM_READER_FETCH_BEHIND` | `reader.fetch_behind` | `5` | How many pages back the reader may fetch beyond the one shown, 0 or more; there is no upper bound, though large numbers slow books down. Each user may fetch less, never more. |

- Every variable is prefixed with `LUM_`. Every secret also accepts a `_FILE` variant (`_file` in the file), and secrets never have a default: a missing secret stops startup.
- A user setting bounded by an instance setting (such as how far the reader fetches ahead) keeps the value the user chose: lowering the instance setting never rewrites `UserSettings`, and reading the user's setting answers the smaller of the two, so a user does not lose their choice to a change they did not make. A user may never choose more than the instance setting in force (`422`), since they would not get it. The interface therefore sends only the settings the user changed, since sending a bounded value back unchanged would replace the saved choice.
- Only `main` calls `config.Load()`. Other packages receive the values through their constructors and never read the environment or the file themselves.
- `Load()` reports every invalid setting at once (`errors.Join`), naming the variable or the file and key that holds it. Add new settings to the `Config` struct, the `settings` table in `config.go` (variable, file key, TOML type, whether it is a path, and how it applies), the tests, `.env.example`, `lum.example.toml` (commented out, so copying it locks nothing) and this table. A setting that needs no restart also goes in `system.Keys`, `system.Settings`, the `SystemSettings` schema and the DTOs, and is read through `system.Current`.
- For development, copy `.env.example` to `.env` (git-ignored), or `lum.example.toml` to `lum.toml` (git-ignored too). The `.envrc` loads `.env` with `dotenv_if_exists`.
