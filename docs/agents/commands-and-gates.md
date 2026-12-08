# Commands and gates

Package manager: **bun**, in `frontend/` only. Go needs no install step.

## Dev servers

```bash
cd frontend && bun run dev
```

```bash
cd backend && go run .
```

**The backend does not run on this machine.** There is no `backend/.env` (checked 2026-09-16) and `backend/config/db.go:83-85` calls `log.Fatal` when `DATABASE_URL` or `DATABASE_NAME` is missing, so `go run .` exits immediately. Running it locally means creating `backend/.env` with an Atlas URI, and that Atlas cluster allowlists the VM's IP.

## Gates

Every gate below was run in this repo on 2026-09-16 and its result recorded in `HANDOFF.md`. Run the frontend gates from `frontend/`: there is no root `package.json` (`ls` of the repo root, 2026-09-16), so `bun run lint` at the root fails with a missing-script error that reads like a broken config.

```bash
cd frontend && bun install && bun run lint
```

```bash
cd frontend && bunx tsc --noEmit
```

```bash
cd frontend && bun run build
```

```bash
cd backend && go build ./... && go vet ./...
```

```bash
cd backend && test -z "$(gofmt -l .)" && echo "gofmt clean"
```

```bash
cd backend && go test ./...
```

## The gates that lie

- **`bun run build` is green while producing the wrong artifact, and there is no tell. CORRECTED 2026-09-16, HANDOFF 9.** `frontend/lib/utils/api.ts:3` and `frontend/lib/utils/wsHelpers.ts:6` fall back to `localhost:8080` when `NEXT_PUBLIC_API_URL` / `NEXT_PUBLIC_API_URL_NO_PREFIX` are unset. Those live only on Vercel; `frontend/.env.local` holds a `VERCEL_OIDC_TOKEN` and nothing else. The values are inlined at build time, so a local build bakes in localhost. **The claim that stood here until 2026-09-16, that the tell is a `console.log` at `api.ts:4` printing the chosen URL, is wrong: that line no longer exists.** It was removed in `bec2350`; `api.ts` is now ten lines with no logging, and a captured build log of the merged tree contains no `apiUrl` line and no `localhost:8080` line at all (grepped 2026-09-16). **The hazard is unchanged and the signal is gone.** A local build proves the code compiles; nothing in its output tells you which API the bundle points at. To check that, read `api.ts:3` against the environment you built in, or check the deployed site rather than the build. `scripts/emoney dev` passes both variables explicitly and is the way to run locally against the real API.
- **`go test ./...` runs something now, but over two packages out of ten. CORRECTED 2026-09-16, HANDOFF 4.** The claim that stood here until then: there were no `_test.go` files at all, so the command printed `[no test files]` for all ten packages and succeeded having run nothing. As of HANDOFF 4-5 it reports `ok` for `manager` and `websocket` (35 cases) and `[no test files]` for the other eight. `controllers`, where the money is actually written, is one of the eight. **What the 35 cover is rejection only**: the branches of `handleBankTransaction`, `handleManageProperties`, `handleTransfer` and `ExtractPropertyDetails` that return an error *before* any call into `controllers/` or `manager/`. **No test in this repo asserts that a valid transaction moves the right money**, because that needs Mongo and there is none on this machine. A green `go test` says bad input is refused; it says nothing about good input. There is still no frontend test runner at all (no test script and no runner dependency in `frontend/package.json`, 2026-09-16).
- **`config.DB` is a nil `*mongo.Database` in a test binary**, so a test that reaches it panics with a nil-pointer dereference rather than failing with an error. The panic site is `controllers/playerControllers.go:154`, verified 2026-09-16. This is the boundary on what any test here can reach: **if a handler calls into Mongo before the branch you want to pin, that branch is untestable** without moving the call or extracting a seam. That is why HANDOFF 5 hoisted the `transactionType` switch above the `controllers.GetPlayer` call in `handleBankTransaction`. Two tests in `websocketManager_test.go` deliberately *assert* this panic, as the only available signal that a value was accepted rather than rejected; if a seam is ever added in front of `GetPlayer` they will start failing, and the comment above `bankTransactionOutcome` says what to change.
- **`gofmt -l .` exits 0 while listing unformatted files.** Use the `test -z` form above. As of 2026-09-16 it lists `backend/models/roomModel.go`.
- **`go build ./...` and `go vet ./...` pass over dead packages.** `backend/middleware/rateLimit.go` defines `RateLimitMiddleware` and nothing imports it: the only `middleware` hit in the Go tree is its own `package` line (grepped 2026-09-16). Go does not flag an unused package the way it flags an unused import.
- **A green `bunx tsc --noEmit` still permits explicit `any`.** `strict` was turned on 2026-09-16, so implicit `any` and unchecked null no longer pass. The claim that they do, which stood here until 2026-09-16, is wrong. What remains permitted: `"skipLibCheck": true` (`frontend/tsconfig.json:9`) and `@typescript-eslint/no-explicit-any` turned off (`frontend/eslint.config.mjs:12`), so an explicit `any` is still invisible to both gates.
- **`bun run lint` genuinely lints.** Verified 2026-09-16 by counting `eslint . -f json` output: 73 files, 0 errors, 0 warnings. A silent pass here is a real pass.

## Fresh checkout

`bun install` in `frontend/` is the whole recipe; `backend/` needs nothing. Verified 2026-09-16 by extracting `git archive HEAD` into an empty directory: `tsc --noEmit` and `bun run build` both passed after `bun install` alone, **without** the gitignored `frontend/next-env.d.ts`, which `frontend/tsconfig.json` names under `include` but does not actually need.
