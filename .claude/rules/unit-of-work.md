---
paths:
  - "cmd/lum/**/*"
  - "internal/application/**/*"
---

# Unit of work

Every HTTP operation runs in exactly one database transaction, opened and closed by `uow.Manager`. Nothing else begins, commits or rolls back a transaction.

- Each handler exposes `MapEndpoints(huma.API)`, which opens a `huma.NewGroup` tagged with the resource name and registers its operations through the route helpers in `cmd/lum/handlers/routes.go` (`get`, `post`, `patch`…, taking optional `func(*huma.Operation)` modifiers), never with `huma.Get` / `huma.Post` directly. `newReadWriteRouters(group, manager)` returns a `read` and a `write` router; choosing one declares whether the operation writes. `Manager.Read` asks for a read-only transaction, which the SQLite driver (`modernc.org/sqlite`) does not enforce, but it opens it with a plain `BEGIN`; `Manager.Write` gets `BEGIN IMMEDIATE` from the `_txlock=immediate` in the DSN `database.Open` builds, so write units queue on `busy_timeout` instead of failing with `SQLITE_BUSY` when a read turns into a write. Creating operations set `o.DefaultStatus = http.StatusCreated`.
- Every operation requires a bearer token: the route helpers apply `requireToken`, which declares the `bearer` security scheme, and the `authenticate` middleware (registered by `handlers.NewAPI`, which `main` and the handler tests use to build the API under `handlers.APIPrefix`, `/api/v1`) rejects requests to such operations without a valid token, with `401` and the `WWW-Authenticate` challenge of RFC 6750. Pass the `public` modifier for the few that need none (the server description, registration, login). An operation gets its user with `currentUser(ctx)`, which loads the account in the unit of work, so a role change or deletion applies at once; administrator-only operations call `requireAdmin` and add the `adminOnly` modifier for their `403`.
- Resources a user may not see answer `404`, as if they did not exist, never `403`; `403` is for a resource the user sees but may not change. Visibility rules are predicates in the application layer (`documents.VisibleTo`, `users.VisibleTo`), applied to every query that reads those entities, counts included.
- An operation is `func(context.Context, *Input) (*Output, error)`. Huma binds and validates `Input` before the wrapper runs; the wrapper then runs the operation in the transaction and commits before Huma writes the response, so a failed commit never reaches the client as a success.
- Errors map to HTTP in `toStatusError`: a `huma.StatusError` (e.g. `huma.Error404NotFound(...)`) passes through, Ent not-found → 404, Ent validation errors → 422, unique-constraint violations → 409, other constraint errors (such as a missing referenced row) → 422, anything else → logged and 500.
- The unit of work opens the `*sql.Tx` itself and binds an Ent client to it (with a driver that makes Ent's own multi-statement transactions join it). Handlers get that client with `uow.Client(ctx)` and hold no `*ent.Client` of their own.
- Work outside the database that the transaction cannot undo, such as a file written to storage, registers its compensation with `uow.OnRollback(ctx, func())`. Compensations run, newest first, when the unit does not commit (an error, a panic or a failed commit), as `CreateDocument` does to delete the bytes it stored.
- Work outside the database that must wait for the commit, such as removing a moved file's old path that readers of the previous state may still open, registers with `uow.OnCommit(ctx, func())`. It runs, in registration order, only after a successful commit, as `documents.Arrange` does.
- Never keep a transaction open across slow external calls (metadata APIs, for example): split the work into separate `Read` / `Write` units around them.
