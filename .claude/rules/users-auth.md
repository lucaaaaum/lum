---
paths:
  - "internal/application/users/**/*"
  - "internal/domain/auth/**/*"
  - "internal/domain/hashing/**/*"
  - "internal/infra/auth/**/*"
  - "internal/infra/hashing/**/*"
  - "cmd/lum/handlers/**/*"
  - "ent/schema/user*.go"
---

# Users and authentication

- `User` is the account: `username` (login), `name` (real name) and `bio`. Keep it lean. `role` (`auth.Role`) is `admin` or `member`: the first account of an instance is the administrator, whatever the `auth.registration` setting says, and `users.Register` counts accounts in the write unit so two first registrations cannot both win. Preferences belong to `UserSettings` (1:1, cascaded), not to `User`: today `default_document_visibility`, `default_document_downloadable`, `default_shelf_visibility`, `default_annotation_visibility`, `profile_visibility` (which applies only while the `auth.user_visibility` setting is `user_choice`) and `reader_fetch_ahead` / `reader_fetch_behind` (NULL until the user chooses; `users.SettingsFromEntity` answers them bounded by the instance limit, through `documents.ReaderFetch.Within`). A user without a row has every default (`users.Settings`), and `users.UpdateSettings` creates it on first change. There is no email for now.
- `username` is normalized by a hook with the PRECIS **UsernameCaseMapped** profile (RFC 8265): NFC, width mapping and lowercasing, so `Machado` and `machado` collide in the unique index. Spaces and other disallowed characters are rejected.
- `name` is the person's real name as one free-form field in natural order, following the W3C guidance on personal names (no given/family split). A hook normalizes it with the PRECIS **Nickname** profile (RFC 8266), which trims and collapses spaces.
- Credentials live outside `User`, one entity per kind, so login methods can be added (OpenID Connect, passkeys) without touching the account. `UserPassword` (one per user) stores only the hash, marked `Sensitive()`, and its `updated_at` is the last password change.
- Planned, for when the login service is written: hash with **Argon2id** (RFC 9106) with the OWASP minimum parameters (19 MiB, t=2, p=1), a random 16-byte salt and the **PHC string format**, which carries the parameters. After a successful login, rehash when the stored parameters are older than the current ones. Normalize the password with PRECIS **OpaqueString** before hashing and apply the NIST SP 800-63B policy: at least 15 characters (8 once MFA exists), up to 256, no composition rules. Hashing happens in the API layer, never in an Ent hook, because Ent should never see the plain password.
