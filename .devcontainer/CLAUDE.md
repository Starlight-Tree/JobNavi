# .devcontainer/ (dev container)

Repo-wide rules: root [CLAUDE.md](../CLAUDE.md).

Compose-based. `devcontainer.json` layers `docker-compose.yml` (only the dev container, `dev`) over `../docker-compose.yml` and starts only `db` with it. The API and the UI run inside `dev` (`scripts/dev.sh`, ports 3200 and 8200). The host's `docker compose up` (root definition only; 3210 and 8210) does not include `dev`.

- The host's Docker socket is never passed in, so containers cannot be controlled from inside. The Docker CLI is there only for the Compose syntax check in `scripts/verify.sh`. `dev` joins `dev-net` (outbound) and `backend-net` (to reach `db`).
- Credentials live in project-only volumes (`jobnavi-claude-config`, `-infisical-config`, `-gcloud-config`, `-playwright-browsers`), never shared with other projects. Never add another project's volume names, machine IDs or service accounts here. Policy and creation steps: [docs/access-separation.md](../docs/access-separation.md).
- `register-mcp.sh` registers MCP servers at user scope if missing (no credentials go into the registration). Before adding or changing one, show the permissions it needs and get approval.
- The everyday gcloud identity is a read-only impersonation (`CLOUDSDK_AUTH_IMPERSONATE_SERVICE_ACCOUNT`; it is set and the service account exists, but impersonation is not verified on a real machine; status in `access-separation.md`).
- gcloud writes: by default do not run them; present the command for the user to run. Only when the user explicitly asks you to run it, show each command and get approval first (the intent of the hook's `ask`).
- The host reads `devcontainer.json` and the Compose files (an `initializeCommand` would run on the host). Show the diff and get approval before changing them.
- `.devcontainer/`, `.git/hooks/`, `.git/config` and `.claude/` (except `handoff/`) are read-only inside the container, so that files the host's git, Claude Code and the dev container CLI read without approval cannot be rewritten from inside. Change them on the host (inside, `git config`, `git push -u` and saving "always allow" fail too). The exact scope: the comments on `dev` in `docker-compose.yml`.
- Relative paths resolve from the repo root, where the first Compose file (`../docker-compose.yml`) is. In `docker-compose.yml` here, `build.context` is `.devcontainer`; the `Dockerfile` is here as well.
- Keep the container rebuildable. Ask before a change that adds a host absolute path, another project's file or an external account (a GCP project ID etc.). Rebuilding is host work; never run it without approval.
- `workspaceFolder` and the `dev` mount target are `/workspaces/jobnavi` (changing them requires recreating the dev container).
- Node is pinned to 24 in `devcontainer.json`. `frontend/node_modules` and `frontend/.next` are volumes of `dev`, separate from the host's, so `npm ci` and builds are fine inside.
- Images: `/data/media` is a volume of `dev`; the root Compose's volume is mounted read-only at `/data/media-compose`. Never change the owner, mode or contents of the latter.
- The `local.ui.group` labels only group the display (VS Code Container Tools). They do not affect behavior.
