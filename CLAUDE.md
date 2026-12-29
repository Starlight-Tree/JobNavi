# CLAUDE.md

Rules for AI agents working on JobNavi (formerly 星庭ジョブ / `hoshiniwajob`; every repo, directory, Docker and DB name is `jobnavi`): a job board for fictional space botanical gardens, run by the fictional 星庭ワークス. All data is dummy.

Stack: Go (`backend/`; standard library + pgx), Next.js + TypeScript (`frontend/`), Postgres 17 (`db/`), Docker Compose.

## Read before implementing

- [README.md](README.md) (entry point; Japanese: [README.ja.md](README.ja.md))
- [docs/development.md](docs/development.md): development, tests, dummy data, CI
- [docs/image-storage.md](docs/image-storage.md): images, migrations, backups, R2
- [docs/image-gen-resources.md](docs/image-gen-resources.md): the ledger (台帳), canonical for the Vertex AI image generation job (deployed settings, successful runs, model). Read it before searching chat history or logs.
- [docs/access-separation.md](docs/access-separation.md): per-project separation of credentials, permissions and MCP
- [docs/ux-research.md](docs/ux-research.md): UI research. [docs/go-migration.md](docs/go-migration.md): the Python-to-Go rewrite of the API
- Area rules: `CLAUDE.md` in `backend/`, `frontend/`, `jobs/image-gen/`, `.devcontainer/`. Path rules: `.claude/rules/`. Read-only research and review agents: `.claude/agents/`. Which doc is canonical for what: [docs/CLAUDE.md](docs/CLAUDE.md).

## Commands

| Purpose | Command |
|---|---|
| Start (dev container) | Inside the dev container: `scripts/dev.sh watch` (without the secrets). On the host: `scripts/dev-start.sh watch <Infisical project ID>` starts the same script and passes the secrets by name. With `watch`, saving Go code rebuilds and swaps the API. UI <http://localhost:3200>, API health check <http://localhost:8200/health> (there is no `/docs` page). Applies migrations on every start; loads no dummy data. Empty DB: [docs/development.md](docs/development.md) 「起動」 |
| Start (root Compose, on the host; README "Quick start") | `docker compose up -d --build`. UI <http://localhost:3210>, API <http://localhost:8210/health>. Runs no migrations and loads no dummy data. Empty DB first: `docker compose up -d db` → `run --rm migrate` → `run --rm seed` → `run --rm seed-images` |
| Backend tests | `cd backend && TEST_DATABASE_URL=<Postgres URL> go test -tags nodynamic -race -count=1 ./...` (Go 1.26 or later). Without `TEST_DATABASE_URL` the DB tests (nearly all) are skipped |
| Backend tools | Dev container: `cd backend && go run -tags nodynamic . migrate\|seed\|seed-images\|images\|search-index`. Host: `docker compose run --rm migrate\|seed\|seed-images\|search-index`, ops image CLI `docker compose run --rm api images …` ([docs/go-migration.md](docs/go-migration.md)) |
| Frontend checks | `cd frontend && npm ci && npm test && npm run build && npm run typecheck` (`typecheck` after `build`) |
| All checks | `scripts/verify.sh [stage]` (stages: backend / frontend / lint / scripts / all). Close to CI, not identical: differences and exit codes are in the script header. Stages it cannot run are reported as 「未実行」, points weaker than CI as 「注記」. Before running, review changes to `verify.sh`, `scripts/` and tests with `git diff` (`.claude/settings.json` lets it run without a prompt) |
| Version consistency | `scripts/check-versions.sh` |
| Sensitive terms | `scripts/check-sensitive-terms.sh [A..B]` (the terms are in untracked `.git/sensitive-terms`; never display them) |

## Layout

| Path | Role | Version |
|---|---|---|
| `backend/` | API (Go): auth, jobs, gardens, images, migrations, seed, ops CLI (subcommands of the one binary `api`) | Go 1.26.10 |
| `frontend/` | UI (Next.js). Calls the API from its server side. Bulk image generation tool: `frontend/scripts/generate-images/` | Node 24 |
| `db/` | Initial schema (`schema.sql`) and master data (`seed_codes.sql`). Applied only on the first start with an empty volume | Postgres 17 |
| `jobs/image-gen/` | Code of the image generation Cloud Run Job (prototype; `test_main.py` exists but is not in CI). May differ from the deployed job: the ledger is canonical | Python 3.11 (not aligned; on hold) |
| `.devcontainer/` | Dev container; the API and the UI run inside it | |
| `backups/` | DB backups. Untracked | |

- Version sources: `backend/go.mod` (Go 1.26.10), `.python-version` (Python 3.13; for the workflow checks and the `scripts/` tests), `.node-version` (Node 24). `scripts/check-versions.sh` checks the other files against them.
- The dev container's Node is pinned to 24 in `devcontainer.json` (`scripts/check-versions.sh` checks it).

## Rules

- Never read `.env`, `backups/` or `.git/sensitive-terms`: they may hold R2 credentials, DB dumps with personal data, and registered terms such as real project IDs (`scripts/check-sensitive-terms.sh` does the checking). Do not crawl with `grep -r .` or `find .`; use `git grep` / `git ls-files`. Never display, log or commit their values.
- Pass credentials through environment variables. Never write them in code, docs, commits or screenshots, `STORAGE_S3_*` values above all.
- The only secrets given to the UI (`frontend/`) are the login (Better Auth) ones: `BETTER_AUTH_SECRET`, `GOOGLE_CLIENT_SECRET`, `DATABASE_URL` (server-side environment variables; no `NEXT_PUBLIC_` prefix). Give it no other secret (`STORAGE_S3_*`, R2 values).
- Never run `infisical login` inside the dev container (it would expose the user's other projects). `scripts/dev-start.sh` passes the secrets from the host; `scripts/dev.sh` gives `GEMINI_API_KEY` to the API only and the login ones to the UI only. Never put them in the container-wide environment ([docs/access-separation.md](docs/access-separation.md)).
- Never change `BETTER_AUTH_SECRET` once it is set. It is used for the signing key in the DB (`auth_jwks`) and to encrypt the Google tokens: after a change everyone appears logged out, and the fix needs the `auth_jwks` rows deleted (approval required). It is registered with `scripts/login-secrets.sh`, which the user runs in their own terminal; agents never run it or see the values.
- Load dummy data only in dev/test environments that pass `DEMO_DATA=allow`. Never point `seed` or `seed-images` at a production DB. The Compose `tools`-profile services do not start on `up`.
- Migrations: only add numbered SQL files. Never rewrite an applied file (its sha256 is recorded; a change stops the runner). Never add `DROP` / `TRUNCATE`. `db/schema.sql` is the 0001 baseline, checked against `baseline_fingerprint.json`. Always back up the DB before applying ([docs/image-storage.md](docs/image-storage.md)).
- Never edit `backend/go.sum` directly; regenerate it with `go mod tidy`. Ask before adding a dependency. Build with `-tags nodynamic` (no lookup of the WebP shared library).
- Error bodies are fixed strings. Never put exception text or server paths in API responses.
- The API checks permissions on every request. A garden can handle only the jobs and images tied to it; another garden's return 404 (existence is not revealed). Job seekers and gardens have separate accounts, sessions and cookies.
- Get approval before real API calls, billing or external writes: bulk image generation (Gemini Batch API), R2 writes, production DB and deploys. Show item counts, call counts and estimated cost first.
- An image generation deploy, model change or storage change is not "done" until the ledger is updated, following its 「6. 変更したときの完了条件」. Record separately: deployed, executed, generation succeeded, saved and retrieved, shown on screen. Identify the successful version by image digest, never by a tag such as `latest` alone. Check with `scripts/inspect-image-gen.sh` (read-only); the agent's everyday identity cannot read `genai-shared-2026`, so the user runs it.
- Ports are 3200 (UI) and 8200 (API) in the dev container, 3210 and 8210 for the root Compose. Never change them (other local services run alongside).
- After a change, run the tests for what you touched before reporting. Never report anything unverified (Docker build, a real browser) as verified.

## On hold

Do not fix these on your own. Propose an approach and get approval first.

- `jobs/image-gen/`: the Python version (3.11), the model name (`gemini-3.1-flash-lite-image`; `frontend/scripts/generate-images/` uses `gemini-nano-banana-2.1`), and the default project ID written in the code.
- The choice of the "draft" (cheap) image generation model: no record has been found (ledger 2.1). The model is not settled.

## Approval required

This table is canonical. An approval covers only that operation, never the next one. Never delegate these to subagents ([.claude/rules/parallel-work.md](.claude/rules/parallel-work.md)).

| Operation | Approval | Enforced by |
|---|---|---|
| Commit | Required (show `git diff --staged` first). Never use `--no-verify` | Text. `guard-git-write.py` rejects `--no-verify` and secrets |
| `git add -A` / `git add .` | Never (name the paths) | `guard-git-write.py` rejects |
| Push, `git reset`, `git restore` | Required | `ask` in `settings.json` |
| Force push (`--force` etc.), rewriting published history | Normally never. Only when the user explicitly asks; show the target and the reason | `ask` and a `guard-git-write.py` confirmation |
| Changing `CLAUDE.md` or `.claude/` (rules, hooks, permissions, skills) | Required (show the diff first) | `CLAUDE.md`: `ask` in `settings.json`. `.claude/`: a protected path of Claude Code itself (per the official docs; not verified on a real machine) |
| Real API calls and billing, R2 writes, production DB and deploys | Required (item counts, call counts, estimated cost first) | Text |
| Applying migrations to the production DB | Required (per operation; DB backup first) | Text |
| `migrate`, `seed` / `seed-images` (`DEMO_DATA=allow`) on dev/test DBs | Not needed when requested (DB backup first; never production) | Text. `seed` refuses without `DEMO_DATA` |
| Write operations of gcloud, gh, wrangler, infisical, prisma, MCP | By default do not run; present the command. Only when the user explicitly asks: show it, get approval, then run | Hooks (`guard-cloud-cli.py`, `guard-deploy-cli.py`) and `ask` |
| Deleting files or data whose use is unknown; undoing operations | Never until the user explicitly instructs | Text |
| New service, language, framework or DB; on-hold items; image generation model or storage changes | Required | Text |

## Git

- Commit messages: Conventional Commits (`type(scope): imperative English summary`). One logical change per commit. In the body, write why and the verification results (limits included).
- Commit directly to `main`. Stage by path. Before committing, check `git diff --staged` for unintended changes.
- Before pushing, check the added lines for secrets and run `scripts/check-sensitive-terms.sh origin/main..HEAD` (a text rule, not enforced; `ask` stops every push, so run it then).
- CI: `.github/workflows/ci.yml` (pushes to `main` and PRs; contents in [docs/development.md](docs/development.md)). It calls no external API and does not deploy.

## Workflow

- Edit only the scope the task names. If something outside it needs changing, propose it; do not change it.
- Leave uncommitted changes alone unless asked, and never include them in a commit.
- Prefer updating an existing doc over creating a new one. Keep this file short; details go in the area `CLAUDE.md` files and `docs/`.
- wrangler, infisical and prisma write commands are sent to confirmation by the hook `.claude/hooks/guard-deploy-cli.py`. It is a copy of DocuNavi's file: to change it, first fix DocuNavi's test `tests/test_guard_deploy_cli.py`, then keep both copies identical. If it blocks you, do not work around it; tell the user.

## Languages

- `CLAUDE.md` files: English, under 150 lines each.
- Commit summaries: English (see Git).
