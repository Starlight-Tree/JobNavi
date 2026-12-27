# frontend/ (UI)

Repo-wide rules: root [CLAUDE.md](../CLAUDE.md). How images work: [docs/image-storage.md](../docs/image-storage.md). UI research record: [docs/ux-research.md](../docs/ux-research.md). View recording, related jobs and recommendations: [docs/recommendation.md](../docs/recommendation.md).

Next.js 16 (App Router), React 19, TypeScript 7, Vitest 5. Node 24 (`engines`: `^22.12.0 || ^24.0.0 || >=26.0.0`; the baseline is 24).

## Layout

| Path | Role |
|---|---|
| `app/(site)/` | Public side: job search (`page.tsx`) and job detail (`recruits/[id]`). Filters (`FilterForm`) are a row of chips at the top, as in DocuNavi's document list; a chip opens a multi-select list. Left sidebar (`AppSidebar`): a button switches it between open and a narrow rail, as in DocuNavi; it starts open and the state is not saved; collapsible only at 1024px and wider, a horizontal bar at the top at 1023px and narrower. Account menu (`AccountMenu`) also holds the theme switch |
| `app/(site)/diagnosis/` | Three-question diagnosis (`/diagnosis`; no login). A GET form (`DiagnosisForm`) puts the answers in the URL query (`employment` `area` `occupation`). Ranking is `rank()` in `src/lib/diagnosis.ts` (counts matched conditions only; no AI or learning). It ranks the first 50 jobs from the API and shows the top 6 |
| `app/(site)/@panel/` | Job detail panel (parallel route). Clicking a card (`SelectableCard`) in the list or the diagnosis results opens the same URL (`/recruits/ID`) to the right of the list (`(.)recruits/[id]`, an intercepting route). Opening it directly or reloading shows the full page (`recruits/[id]/page.tsx`). Both render `RecruitDetailView` |
| `app/(auth)/` | Job seeker login: Google only, as in DocuNavi; the first login registers the user. 「Google でログイン」 is a server-action form (`googleLoginAction`). `/register` only redirects to `/login`. No sidebar; the top bar has only 「← 求人を探す」 and the theme switch |
| `app/api/auth/[...all]/` | Better Auth entry point (Google round trip, cookies, JWKS at `/api/auth/jwks`). Returns 503 when the settings are missing. Settings and the DB connection: `src/lib/auth.ts` (user tables are prefixed `auth_`; `backend/migrations/0004_better_auth.sql`). For the API, `userToken()` in `src/lib/session.ts` gets a short-lived JWT with `auth.api.getToken` and sends it as a Bearer token |
| `app/garden/` | Gardens: login, dashboard, per-job image management (`recruits/[id]/images`). Same sidebar component as `(site)` (before login it lists no destinations and the account menu has only the theme) |
| `src/actions/` | Server actions (`'use server'`): they receive forms, validate, then call the API |
| `src/lib/` | `api.ts` (API calls; server side only), `session.ts` (cookies), `search.ts` (URL conditions), `validation.ts` and others |
| `src/components/` | Components. Tests sit beside them (`*.test.tsx`) |
| `public/images/generated/` | Generated images, tracked in Git. Also the source files for `seed-images` |
| `scripts/generate-images/` | Bulk image generation (Gemini Batch API; billed). Steps: the README there |

## Rules

- Call the API from the server side (server actions, Server Components). The browser never calls the API directly, so do not rely on CORS.
- The job seeker's login state is a Better Auth HttpOnly cookie, never handed to browser JavaScript. The API gets a 15-minute JWT derived from it. Garden login is separate (`hj_garden_session`; the token is in an HttpOnly cookie).
- Never put a secret in `NEXT_PUBLIC_*` (it is bundled and readable by anyone). None is used today.
- Environment variables: `API_BASE_URL` `IMAGE_PUBLIC_BASE_URL` `SESSION_COOKIE_SECURE`, plus the login ones read only by the UI server (Better Auth): `BETTER_AUTH_URL` `BETTER_AUTH_SECRET` `GOOGLE_CLIENT_ID` `GOOGLE_CLIENT_SECRET` `DATABASE_URL`. None takes the `NEXT_PUBLIC_` prefix.
- `DATABASE_URL` carries the same credentials as api and migrate. There are no per-table grants, so using only the `auth_` tables is a convention kept in code. The UI container uses the DB only for login; jobs and all other data go through the API.
- Never change `BETTER_AUTH_SECRET` once it is set (reason and recovery: root `CLAUDE.md`). If the UI is used before `migrate`, it stays broken until the UI is restarted. Swallowed exceptions log one line through `src/lib/auth-log.ts`.
- The Better Auth cookie prefix is `jobnavi` (the default `better-auth` would clash with DocuNavi on the same localhost).
- `Secure` on the garden session cookie (`hj_garden_session`) is decided by `sessionCookieSecure()` in `src/lib/cookie-secure.ts`: on by default in production (`NODE_ENV=production`), removed only by an explicit `SESSION_COOKIE_SECURE=false` (for running a production build, `next start`, locally over http); `true` forces `Secure` in every environment; any other value (`1`, `yes`, empty) is not explicit and follows `NODE_ENV`, so a typo cannot drop `Secure` in production; off by default in development (`next dev`, the Compose `frontend`). It covers the garden cookie only, not the Better Auth cookies (`jobnavi.*`).
- `IMAGE_PUBLIC_BASE_URL` must equal the API's value. `next.config.ts` limits external images (`remotePatterns`) to `images/` on that origin. Never widen it.
- Never remove `agentRules: false` from `next.config.ts` (it stops `next dev` from generating `AGENTS.md` automatically). Keep `logging.serverFunctions: false` too: it keeps emails and the like out of the terminal.
- Keep the theme (light / dark / system) in `src/lib/theme.ts`. Colors come only from the variables in `app/globals.css`: never hardcode a color (`#xxxxxx`, `rgba`) outside the variable definitions (`theme.test.ts` fails).
- Write the dark values in two places with identical content: the OS-following `@media` block and `:root[data-theme='dark']` (`theme.test.ts` checks they match). Add a new color variable to both light and dark; text must meet WCAG AA (4.5:1).
- The theme storage key is `jobnavi-theme`. The pre-paint script in `app/layout.tsx` reads the same key.
- Job detail panel (`app/(site)/@panel/`): at 1280px and wider a non-modal beside the list, at 1279px and narrower a full-screen sheet (`role="dialog"`). The breakpoint is in two places, `WIDE` in `RecruitPanel.tsx` and `@media` in `app/globals.css`: change both.
- When you add a screen with cards under `(site)`, add an empty `@panel/<path>/page.tsx` for it (otherwise closing the panel on that screen does not restore the URL).
- The pager below the list (`PagerBar`) is a `position: sticky` bar (`.pager` in `app/globals.css`). It sits inside `.results` and stops right under the last card. It uses plain links to `?page=N` and is hidden when there are 0 results. It stacks below the filter list (20) and the detail panel (`--peek-z`).
- View recording: the client component `ViewBeacon` calls the server action `recordViewAction` (`src/actions/recruit-events.ts`) exactly once, from `useEffect`. Never call it during render (prefetches and bots must not count). Place it on both the full page and the panel. When not logged in it calls no API; failures are swallowed. The API merges repeated views of one job within 30 minutes into one.
- 「関連する求人」 and 「あなたへのおすすめ」 are secondary. If they cannot be loaded, omit the whole section and never break the page (`src/lib/load-related.ts` never throws; it returns `[]`). Ranking and the basis of the wording: [docs/recommendation.md](../docs/recommendation.md) (no machine learning).
- UI validation never replaces API validation. The format and size checks in `garden-images.ts` are a first pass; the real check is the API.
- When you replace or regenerate an image under `public/images/generated/recruits/`, update its `sha256` in `backend/demo_images.json` in the same change. `seed-images` skips images that do not match.
- Bulk image generation is billed. Before running it, show the number of images and the estimated cost and get approval (`--dry-run` is free). Pass the key (`GEMINI_API_KEY`) through `scripts/generate-images/.env` (untracked) or an environment variable; never display it.
- After changing the UI, check it with Playwright, following the precedent in `docs/ux-research.md`. The reference width is 1280px; at 390px only confirm there is no horizontal scroll.

## Running tests

```bash
# Run on the host (never npm ci in the dev container's working tree; see below)
cd frontend
npm ci
npm test            # vitest (jsdom); tests sit beside the sources in src/ (*.test.ts / *.test.tsx)
npm run build
npm run typecheck   # after build (uses .next/types)
```

- `vitest.config.ts`: `environment: 'jsdom'`, `restoreMocks: true`, `src/test/setup.ts`. Never call the real API or the network: spy on `fetch` with `vi.spyOn(globalThis, 'fetch')` and replace `next/headers` and `next/navigation` with `vi.mock`.
- `node_modules` and `.next` are kept separate for the host and the Compose container (native dependencies differ per OS). `npm ci` in this folder from the dev container can overwrite the host's `node_modules`: copy the folder elsewhere to check.
- No linter (eslint etc.) is set up.
