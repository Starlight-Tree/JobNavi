# backend/ (API)

Repo-wide rules: root [CLAUDE.md](../CLAUDE.md). Scope and verification of the Python-to-Go rewrite: [docs/go-migration.md](../docs/go-migration.md). Images, migrations, backups: [docs/image-storage.md](../docs/image-storage.md).

- Go 1.26 (`go.mod`). Standard library + `pgx` (raw SQL; no ORM, no migration tool). One flat `package main`.
- Build with `-tags nodynamic` (WebP uses only the built-in libwebp; no shared-library lookup).
- Dependencies: `go.mod` / `go.sum`. Never edit them directly (`go mod tidy`). Ask before adding a dependency.
- File map: the 「構成」 table in [docs/go-migration.md](../docs/go-migration.md).
- One binary, `api`: no argument or `serve` runs the API; the other subcommands are `migrate` `seed` `seed-images` `images` `search-index` `embed-recruits` `healthcheck`.

## Rules

- Always pass SQL values as parameters. Only fixed fragments (table names, the skeleton of a condition) may be concatenated. pgx runs in Exec mode (`QueryExecModeExec`), so integer arguments are sent as `int8`: where the type is ambiguous (`make_interval(mins => …)`, `pg_advisory_xact_lock`), add a cast such as `$1::int`.
- Register images only through `registerImage` (`image_service.go`). Garden uploads, the ops CLI and seed share its validation and registration. Never write to `images` by another path. The storage key is `images/<uuid>.<ext>`. Never overwrite a key with different content. Never create signed URLs.
- Write the intent to the DB first, then touch storage. For a delete, settle the DB first, then remove the object. Never change this order (header of `image_service.go`).
- Never register an image while holding `FOR UPDATE` on the garden row (`garden_accounts`): the `images` foreign key waits on it and the request hangs.
- Migrations: only add `migrations/NNNN_name.sql` with a new number. Never rewrite an applied file; never add `DROP` / `TRUNCATE`. After changing `db/schema.sql`, check that `baseline_fingerprint.json` and `TestMigrate*` in `cli_test.go` still agree. SQL is embedded in the binary (`go:embed`): rebuild after adding a file.
- The search view `recruit_search` never bundles rows by JOINing junction tables (arrays come from `ARRAY(SELECT …)`; 0008).
- Keyword normalization lives in one place, the DB functions `search_fold` and `recruit_search_text` (0009). When one function calls another, prefix it with `public.` (`TestBackupAndRestoreRoundtrip` guards this).
- The search engine (Meilisearch) is a copy and returns ids only. SQL always decides visibility, filters and permissions. The indexed columns (`engineSearchable`) must equal the columns `recruit_search_text` covers.
- Error bodies are fixed strings. Never put exception text, paths or connection targets in responses or logs (`s.dbFailure` logs only the type). An auth failure must not reveal, by response time or wording, whether an email exists.
- The response shape (field order, error text, 422, 405, CORS) is the same as the old Python API. To change it, regenerate `testdata/golden_read.json` and check the effect on the UI (`frontend/src/lib/types.ts`).
- Check permissions in the SQL conditions. Never trust the UI. Another garden's items return 404.
- Take a job seeker's ID only from the `sub` of a verified JWT (`users.auth_user_id`). Verify signatures only with the JWKS public keys (ES256 / RS256); never switch to a shared secret or `alg=none` (`jwt.go`).
- Take `DEMO_DATA`, `STORAGE_S3_*` and other credentials only from environment variables. Never put them in logs or errors.

## Running tests

```bash
cd backend
TEST_DATABASE_URL=postgresql://postgres@127.0.0.1:55432/postgres go test -tags nodynamic -race -count=1 ./...
```

- Without `TEST_DATABASE_URL` (Postgres 17) the DB tests (nearly all) are skipped. A run that passes with skips verifies nothing.
- `TestBackupAndRestoreRoundtrip` also needs `/usr/lib/postgresql/17/bin/pg_dump` (skipped without it; CI installs it and checks for zero skips).
- The tests create a template DB (`jobnavi_go_template`) and clone it per test (`jobnavi_go_t_*`). They DROP other DBs on the same server: always point `TEST_DATABASE_URL` at a test-only server.
- No external service is called: S3, Meilisearch and JWKS are fake servers (`storage_test.go`, `search_test.go`, `testutil_test.go`). Images are made for the tests.
- Put a new test in `<target>_test.go`, named after the file under test.
- Without Go on the host, run in a `golang:1.26.10` container (`docker run --rm -v "$PWD/..":/repo -w /repo/backend golang:1.26.10 go test …`).
