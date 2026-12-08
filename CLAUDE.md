# emoney

Monopoly-style money game. `frontend/` is Next.js (bun, in `frontend/` only). `backend/` is Go (Gin, gorilla websocket, MongoDB Atlas). No code standard doc exists: the configs are the rule (`frontend/eslint.config.mjs`, `frontend/tsconfig.json`, `gofmt`). Follow the house patterns in the file you edit.

Before scoping, planning or building a feature, read `docs/AGENT-PRACTICES.md` (process standard). Read `HANDOFF.md` (what is true) first, every session. `PASSOFF.md` is what is next. All three are gitignored on purpose: never commit them, never list them in `git add`, never assume a clone has them.

## Rules that get broken

- **Never run `git commit`, `git push`, `git add -A` or `git add .`.** Several sessions share this checkout and only Zach knows which uncommitted file belongs to which. When work is ready: run `git status --short`, then print exactly two copyable `bash` blocks: `git add` naming the exact files this session touched, then `git commit` naming those same files with a short all-lowercase message. Never add a `Co-Authored-By:` trailer or a "Generated with" line, on a commit or a pull request.
- **Run frontend gates from `frontend/`.** There is no root `package.json`.
- **Read `gofmt`'s output, not its exit code.** The gate is `test -z "$(gofmt -l .)"`. `backend/models/roomModel.go` is listed as unformatted (2026-09-16).
- **A green local `bun run build` can be wrong with no tell.** With the API env vars unset (normal locally) it bakes `localhost:8080` into the bundle. Verify on the deployed site, or run locally with `scripts/emoney dev`.
- **The websocket contract is typed on the frontend only.** Nothing checks Go and TS agree. Change both sides in one commit and grep the other side for the literal before renaming any event.
- **No drive-by fixes.** Note other findings and raise them. Do not fold them into an unrelated change.

## Gates

```bash
cd frontend && bun install && bun run lint
cd frontend && bunx tsc --noEmit
cd frontend && bun run build
cd backend && go build ./... && go vet ./...
cd backend && test -z "$(gofmt -l .)" && echo "gofmt clean"
cd backend && go test ./...
```

Dev: `cd frontend && bun run dev`. The backend does not run on this machine (no `backend/.env`; `log.Fatal` without `DATABASE_URL` and `DATABASE_NAME`). Green `go test` proves bad input is refused, not that good input moves the right money. No CI. No frontend test runner. Explicit `any` passes every gate.

## Never do this

- Never run a second backend instance or use an autoscaler. Rooms live in process memory, so a replica silently splits rooms.
- Never trust a local `bun run build` as proof the deployed frontend is right.
- Never reintroduce `next-pwa` or `@serwist/next` (they fail `next build` under Turbopack).
- Never move ESLint off 9.x (9.17 is too old for `eslint/config`; 10.x breaks `eslint-plugin-react`).
- Never run `vercel deploy --prod` from `frontend/`. Deploy from the repo root.
- Never assume a merged backend change is live. Ship it: `EMONEY_HOST=emoney EMONEY_HEALTH_URL=https://api.emoney.club ./backend/deploy/deploy.sh`.
- Never `git checkout --` or `git stash` to undo an experiment (both reach other sessions' files). Copy the file aside and restore with `cp`.
- Never add a Next-side data layer or route handlers without asking. Never "fix" the missing auth or hand-edit generated shadcn markup in `frontend/components/ui/` (token and `className` edits to `drawer`, `dialog`, `sonner`, `button` are allowed).
- A new CORS origin needs a backend code change (`backend/main.go:22-26`) and a manual redeploy.

## Map

`frontend/app/` pages only. `frontend/components/` UI by feature. `frontend/lib/utils/` axios and ws helpers. `frontend/types/` wire shapes. `backend/controllers/` Gin handlers. `backend/models/` Mongo structs. `backend/websocket/` hub and events. `backend/deploy/` systemd, Caddy, `deploy.sh`.

## Read when needed

| File | Question it answers |
|---|---|
| `docs/agents/stack.md` | Which versions, drivers and tools does the repo use? |
| `docs/agents/architecture.md` | How do the deployables, transports, auth and CORS work? Where does each kind of code go? Which `components/ui/` files are hand-written? |
| `docs/agents/commands-and-gates.md` | How do I run the dev servers and each gate? Why does each gate lie? How do I set up a fresh checkout? |
| `docs/agents/never-do-this.md` | Why is each "never" rule there? |
