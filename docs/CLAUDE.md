# docs/ (documents)

Repo-wide rules: root [CLAUDE.md](../CLAUDE.md). Rules for editing documents: [.claude/rules/docs.md](../.claude/rules/docs.md).

## Which document is canonical for what

| Topic | Document |
|---|---|
| Image generation (the Vertex AI job): deployed settings, successful runs, model, storage, completion criteria | [image-gen-resources.md](image-gen-resources.md) (the ledger, 台帳; canonical) |
| Where the verification output backing the ledger is kept (its current contents: that README and the ledger) | [image-gen-evidence/](image-gen-evidence/README.md) |
| How job and garden images are stored (object storage, DB, backups, migrations). The image generation job's output location is in the ledger | [image-storage.md](image-storage.md) |
| Policy and current state of separating credentials, permissions and MCP per project | [access-separation.md](access-separation.md) |
| Local development, tests, checks, dummy data, CI | [development.md](development.md) |
| The Python-to-Go rewrite of the API: background, scope, verification, intended differences, unverified points | [go-migration.md](go-migration.md) |
| API contract and ranking for related jobs and recommendations (view recording) | [recommendation.md](recommendation.md) |
| Research record for the job search screen (append later research) | [ux-research.md](ux-research.md) |
| Reference kept from the old system (PHP) | [legacy-reference.md](legacy-reference.md) |
| The history rewrite and the table mapping old commit hashes | [history-rewrite.md](history-rewrite.md) |

## Recording decisions

- Write a decision and its date in the document it concerns: image generation and storage in the ledger, permissions and credentials in `access-separation.md`, on-hold policies under "On hold" in the root [CLAUDE.md](../CLAUDE.md).
- Write each decision in one place; from other documents, point to it by section name.
- If decisions grow hard to find, propose separately to keep them in `docs/decisions/`, one file per decision.
