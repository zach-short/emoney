# Never do this: reasons and detail

The one-line rules are in `CLAUDE.md`. This file holds the full wording and the reason for each.

- Never run a second backend instance, or put the backend behind an autoscaler. It splits rooms silently (`backend/websocket/websocketManager.go:23`).
- Never trust a local `bun run build` as evidence the deployed frontend is right. There is no longer an `apiUrl` line in the build output to check (see `commands-and-gates.md`, "The gates that lie"). Verify against the deployed site, or run locally through `scripts/emoney dev`, which passes both API variables.
- Never reintroduce `next-pwa` or `@serwist/next`. Both register a webpack config, which fails `next build` now that Turbopack is the default. Installability rests on `frontend/app/manifest.ts` alone; Chrome no longer requires a service worker.
- Never move ESLint off 9.x. 9.17 is too old for `eslint/config`; 10.x breaks `eslint-plugin-react` through `eslint-config-next`.
- Never run `vercel deploy --prod` from `frontend/`. Vercel applies the project's Root Directory (`frontend`) to whatever is uploaded, so it would look for `frontend/frontend`. Deploy from the repo root.
- Never assume a merged backend change is live. Ship it with `EMONEY_HOST=emoney ./backend/deploy/deploy.sh` and set `EMONEY_HEALTH_URL=https://api.emoney.club` so the script proves the process *and* Mongo are up.
- Never `git checkout --` or `git stash` to undo an experiment. Both reach files belonging to other sessions. Copy the file aside and restore it with `cp`.

## Repo conventions

- There is no per-language code standard in this repo yet. `docs/` holds only `AGENT-PRACTICES.md` (gitignored). Until a standard is written, the configs are the rule: `frontend/eslint.config.mjs`, `frontend/tsconfig.json`, and `gofmt` for Go. Follow them, and follow the house patterns in the file you are editing.
- `docs/AGENT-PRACTICES.md` is the process standard, adapted to this repo on 2026-09-16. Do not ask how the flow works; it is written down. `HANDOFF.md` is what is true, `PASSOFF.md` is what is next.
- `HANDOFF.md`, `PASSOFF.md` and `docs/AGENT-PRACTICES.md` are gitignored on purpose (`~/.config/git/ignore:4-6`, dated 2026-09-14).
- No drive-by fixes. Fix what the task is. Note anything else you find and raise it; do not fold it into an unrelated change, where it hides in the diff and in its review.
