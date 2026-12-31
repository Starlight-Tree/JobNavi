# JobNavi

[![CI](https://github.com/Starlight-Tree/JobNavi/actions/workflows/ci.yml/badge.svg)](https://github.com/Starlight-Tree/JobNavi/actions/workflows/ci.yml)

English | [日本語](README.ja.md)

JobNavi (星庭ジョブ) is a fictional job board for botanical gardens on the Moon, in orbital cities and on the planet Zahard (Go, Next.js, Postgres 17, Docker Compose). The operator "Hoshiniwa Works", the place names, the currency "lumi" and all data are made up.

| Job search (with counts per filter) | Job detail (with images) |
|---|---|
| <a href="docs/images/search.png"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/search-dark.png"><img alt="Job search: filter chips with a count for each option, and job cards with a thumbnail, tags and salary" src="docs/images/search.png"></picture></a> | <a href="docs/images/detail.png"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/detail-dark.png"><img alt="Job detail: the hero image, a gallery and the job's conditions" src="docs/images/detail.png"></picture></a> |

## Features

- **Job search:** filters (employment type, area, station, occupation) live in the URL. Each option shows its count, and selected filters are chips you can remove. Keyword search can also rank by BM25 and embeddings (optional; [docs/development.md](docs/development.md)).
- **Three-question diagnosis:** `/diagnosis` needs no sign-in and lists up to six jobs that match the answers, each with the conditions that matched.
- **Related jobs and recommendations:** ranked from what job seekers viewed and from matching conditions ([docs/recommendation.md](docs/recommendation.md)).
- **Separate logins for job seekers and gardens:** job seekers sign in with Google (Better Auth), gardens with a password (argon2). The API checks permissions in SQL on every request, and another garden's job is a 404.
- **Image management by gardens:** add by drag and drop, reorder, set the hero image, delete. The API validates each file and re-encodes it without location data ([docs/image-storage.md](docs/image-storage.md)).
- **Swappable image storage:** the files live in storage (a folder in development, or an S3-compatible bucket such as Cloudflare R2), the links to jobs live in the DB, and `reconcile` reports any mismatch.
- **Numbered SQL migrations:** applied files are checked by sha256 to detect edits.

## Development approach

**AI-assisted development under written rules, with design records and tests.**

- **Rules for the AI:** [CLAUDE.md](CLAUDE.md) lists what needs approval (commits, pushes, real APIs), and the hooks in `.claude/hooks/` reject risky commands.
- **Design records:** the research behind the search screen ([docs/ux-research.md](docs/ux-research.md)) and the rewrite of the API from Python to Go ([docs/go-migration.md](docs/go-migration.md)).
- **Verification:** Go tests on a throwaway Postgres 17 (CI fails if any test is skipped), plus frontend tests, build and typecheck.

## Quick start

Docker is required. On a new machine (empty DB), run `migrate`, `seed` and `seed-images` once each; `up` does not start them.

```bash
docker compose up -d db
docker compose run --rm migrate       # migrations
docker compose run --rm seed          # dummy jobs and accounts
docker compose run --rm seed-images   # dummy images
docker compose up -d --build
```

Open <http://localhost:3210> (API health: <http://localhost:8210/health>). The dummy garden account is local only: `hoshiniwa-garden@example.com` with the password `star-garden-demo`, at <http://localhost:3210/garden/login>. Job seekers sign in with Google, which needs your own OAuth client. To use it from this quick start (port 3210), also register the redirect URI for port 3210 ([docs/development.md](docs/development.md), "Google でのログイン"); with only the port-3200 URI registered, sign-in is not expected to work.

Development happens in the dev container (`.devcontainer/`, "Reopen in Container" in VS Code). Inside it, `scripts/dev.sh` serves the same screens at <http://localhost:3200>.

Google sign-in, the tests, and the rule never to change `BETTER_AUTH_SECRET` once it is set are in [docs/development.md](docs/development.md) (in Japanese).

## How it works

```mermaid
flowchart LR
    G["Garden uploads<br/>an image"] --> A["Go API<br/>checks format,<br/>size, dimensions"]
    A --> E["Re-encodes it<br/>without location data"]
    E --> S[("Storage<br/>folder or R2")]
    E --> D[("Postgres<br/>which job shows it")]
    S --> P["Public URL<br/>(the browser fetches)"]
```

An uploaded image always goes through the API, never straight to storage. The API accepts JPEG, PNG and WebP, re-encodes the file without EXIF or location data, and keeps the file in storage and its link to the job in the DB. Details: [docs/image-storage.md](docs/image-storage.md) (in Japanese).

## Architecture

```mermaid
flowchart LR
    B[Browser] --> F["Next.js<br/>frontend (:3210)"]
    F -->|"called from the server side"| A["Go API<br/>backend (:8210)"]
    A --> DB[("Postgres 17")]
    A -->|saves images| S[("Storage<br/>folder / Cloudflare R2")]
    B -->|fetches images| S
```

Docker Compose runs the DB, the API and the UI; there is no production deployment. The browser never calls the API directly: the server side of the UI does, sending the signed-in job seeker's short-lived JWT, which the API verifies. The browser fetches images from a public URL.

## Documentation

The documents are in Japanese.

### Start here

| Document | Contents |
|---|---|
| [docs/development.md](docs/development.md) | Layout and versions, startup, tests, dummy data, migrations, CI |

### Planning and requirements

| Document | Contents |
|---|---|
| [docs/ux-research.md](docs/ux-research.md) | Research on the job search screen and the design chosen |

### Design

| Document | Contents |
|---|---|
| [docs/image-storage.md](docs/image-storage.md) | How images work, settings, migrations, backup and restore, R2 |
| [docs/recommendation.md](docs/recommendation.md) | How related jobs and recommendations are ranked, and the limits |
| [docs/access-separation.md](docs/access-separation.md) | Per-project separation of credentials and permissions |
| [CLAUDE.md](CLAUDE.md) | Rules for AI coding agents (each folder has one too) |

### Verification and records

| Document | Contents |
|---|---|
| [docs/go-migration.md](docs/go-migration.md) | Scope of the Python-to-Go rewrite of the API and how equivalence was checked |
| [docs/image-gen-resources.md](docs/image-gen-resources.md) | Settings and verification record of the image generation job (prototype) |

## About this repository

A personal project published as a portfolio, built to explore: authentication and permission separation between two kinds of users (job seekers and gardens), safe acceptance and storage of uploaded images, and migrations that do not damage an existing DB. It contains no secrets (`.env` is outside Git; only `.env.example` is committed). Pattern-based secret checks are not a complete guarantee.

## License

[MIT](LICENSE)
