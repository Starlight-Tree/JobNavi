# .devcontainer/ (dev container)

Repo-wide rules: root [CLAUDE.md](../CLAUDE.md).

Compose-based. `devcontainer.json` layers `docker-compose.yml` (only the dev container, `dev`) over `../docker-compose.yml` (the app: `db` `api` `frontend`; shared with the host's `docker compose up`). The host's `docker compose up` (root definition only) does not include `dev`.

- Docker goes through a dedicated proxy; the host socket is never passed in. `docker-proxy/compose.yml` (`wollomatic/socket-proxy`) allows only `start` / `stop` / `restart` of the three containers, plus reads. `dev` connects with `DOCKER_HOST=tcp://jobnavi-docker-proxy:2375` and joins only the network `jobnavi-dev` (it cannot reach `api` or `db` directly). Never widen what is allowed.
- Credentials live in project-only volumes (`jobnavi-claude-config`, `-infisical-config`, `-gcloud-config`, `-playwright-browsers`), never shared with other projects. Never add another project's volume names, machine IDs or service accounts here. Policy and creation steps: [docs/access-separation.md](../docs/access-separation.md).
- `register-mcp.sh` registers MCP servers at user scope if missing (no credentials go into the registration). Before adding or changing one, show the permissions it needs and get approval.
- The everyday gcloud identity is a read-only impersonation (`CLOUDSDK_AUTH_IMPERSONATE_SERVICE_ACCOUNT`; it is set and the service account exists, but impersonation is not verified on a real machine; status in `access-separation.md`).
- gcloud writes: by default do not run them; present the command for the user to run. Only when the user explicitly asks you to run it, show each command and get approval first (the intent of the hook's `ask`).
- `initializeCommand` runs on the host, so editing `devcontainer.json` changes host behavior. Show the diff and get approval.
- `.devcontainer/`, `.git/hooks/`, `.git/config` and `.claude/` (except `handoff/`) are read-only inside the container, so that files the host's git, Claude Code and `initializeCommand` read without approval cannot be rewritten from inside. Change them on the host (inside, `git config`, `git push -u` and saving "always allow" fail too). The exact scope: the comments on `dev` in `docker-compose.yml`.
- Relative paths resolve from the repo root, where the first Compose file (`../docker-compose.yml`) is. In `docker-compose.yml` here, `build.context` is `.devcontainer`; the `Dockerfile` is here as well.
- Keep the container rebuildable. Ask before a change that adds a host absolute path, another project's file or an external account (a GCP project ID etc.). Rebuilding is host work; never run it without approval.
- `workspaceFolder` and the `dev` mount target are `/workspaces/jobnavi` (changing them requires recreating the dev container).
- Node is the `node:2` feature default with no pinned version (CI and the Compose `frontend` use 24; v26.13.1 measured here 2026-11-20).
- The `local.ui.group` labels only group the display (VS Code Container Tools). They do not affect behavior.
