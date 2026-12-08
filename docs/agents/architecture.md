# Architecture

- **Two deployables in one repo.** `frontend/` goes to Vercel (auto-deploys on push to `main`). `backend/` goes to one GCP e2-micro VM behind Caddy and is deployed **by hand**. Merging is not shipping for the backend.
- **Exactly one backend instance, ever.** Room membership lives in process memory: `clients map[string]map[*Client]bool` at `backend/websocket/websocketManager.go:23`. A second replica silently splits rooms: players stop seeing each other's moves, and nothing errors.
- **The Next app is a pure client of the Go API.** There are no Next route handlers and no server actions touching data (`find frontend/app -name route.ts` returns nothing, 2026-09-16). Two transports: REST through axios (`frontend/lib/utils/api.ts`) and one websocket per room at `/v1/ws/room/:code` (`frontend/lib/utils/wsHelpers.ts:3-8`). Do not add a Next-side data layer without asking, because it would be a second way to reach Mongo.
- **Every backend route is unauthenticated.** `backend/routes/routes.go` has no middleware, and every auth line in `frontend/lib/utils/api.ts` is commented out (lines 31-41, 72-77). Anyone with a room code can move money or `DELETE` the room. This is the current design, not an oversight to fix in passing.
- **CORS is a hardcoded allowlist** at `backend/main.go:22-26`: `http://localhost:3000`, `https://emoney.club`, `https://www.emoney.club`. A new frontend origin needs a backend code change *and* a manual redeploy.
- **The websocket contract is typed on the frontend only.** Go sends `Message{Type string, Payload interface{}}` (`backend/websocket/types.go:12-15`) and builds every payload as an inline `map[string]interface{}` at the send site. The event names are bare string literals in `backend/websocket/handler.go` and `backend/websocket/websocketManager.go`. The frontend declares the real shapes in `frontend/types/events.ts` and `frontend/types/payloads.ts`. Nothing checks the two agree, in either direction. Change both sides in the same commit, and grep the other side for the literal before renaming any event.

## Directory map

| Path | Belongs here | Does not |
|---|---|---|
| `frontend/app/` | Routed pages only: one `page.tsx` per route, plus `layout.tsx` and `manifest.ts` | Components, data helpers, types, API route handlers |
| `frontend/components/` | Reusable UI, grouped by feature (`room/`, `players/`, `property/`, `containers/`, `loaders/`, `navbar/`) | `ui/` is generated shadcn primitives: regenerate, do not hand-edit (see the exception below) |
| `frontend/lib/utils/` | The axios client, the websocket URL/send helpers, player and property helpers | React hooks (those go in `hooks/`), component markup |
| `frontend/types/` | The shared wire shapes: `events.ts`, `payloads.ts`, `schema.ts` | Component prop types local to one file |
| `backend/controllers/` | Gin handlers: request in, response out | Mongo queries expressed inline; put reusable reads in `services/` or `projections/` |
| `backend/models/` | Mongo document structs and their bson tags | Business logic |
| `backend/websocket/` | The hub (`websocketManager.go`), the upgrade handler, and the event structs | Anything that assumes more than one process |
| `backend/deploy/` | systemd unit, Caddyfile, `deploy.sh`, env example | Secrets: the real env lives at `/etc/emoney/emoney.env` on the VM |

## Exception to the `components/ui/` rule

Ratified 2026-09-22 (UI-facelift GATE 1, decision `D8` in `DESIGN.md`, archived 2026-09-24 to `~/Developer/zach-short/archive/emoney/ui-facelift/DESIGN.md` after the effort closed). The rule narrows to: **regenerate the primitives; the theming layer over them is ours.** Token and `className` changes to `drawer.tsx`, `dialog.tsx`, `sonner.tsx` and `button.tsx` are sanctioned. They are what makes the theme reachable, and wrapping each primitive to avoid the rule would add a file per component to work around a rule whose purpose is already served. Structural edits to generated markup are still forbidden.

Only 7 of the 17 files in `frontend/components/ui/` are generated shadcn (verified 2026-09-22). The rest (`button-custom.tsx`, `link.tsx`, `cusotm-link.tsx`, `reason-select.tsx`, `toasts.tsx`, `fonts.ts`, `helper-funcs.ts`, `install-app-button.tsx`, `return-to-menu.tsx`, `loader.tsx`) are hand-written house files the rule never meant to cover.
