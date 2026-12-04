# Agent instructions

Read `PLAN.md` for the product specification before changing behaviour. This file covers how the code is organised and the conventions to keep.

## Layout

```
cmd/postview/          entry point; commands live in internal/cli
internal/
  app/                 composition root: builds components from config, runs servers and jobs
  config/              environment configuration
  domain/              core types and sentinel errors (no dependencies)
  access/              authorization rule chain: Can(principal, action, artifact)
  auth/                sign-in providers (google, devlogin), sessions, bearer tokens, signer, cross-origin handoff
  oauth/               OAuth 2.1 authorization server used by MCP clients
  store/               persistence ports; store/sqlite implements them
  blob/                content-addressed file storage; blob/fs implements it
  artifact/            artifact kinds (detect, build); artifact/office converts decks
  appdata/             per-artifact live collections: change log + current state, key-value store
  settings/            instance settings edited in the admin panel
  service/             use cases; the only layer that calls access.Can
  api/                 JSON API and browser auth flows on the app origin
  content/             serves artifact origins (<slug>.<content-domain>)
  datahttp/            live data endpoints on artifact origins (snapshot, SSE, ops, key-value)
  mcpserver/           MCP tools
  backup/              backup targets (directory, S3) and restore
  client/, credentials/, bundler/   CLI support
  diskguard/, ratelimit/, lock/, sqlitex/, httpx/, mimetype/   small infrastructure helpers
web/                   dashboard (React, Vite, Tailwind), embedded via go:embed
jsruntime/             browser libraries for React artifacts and the document viewers, embedded
sdk/                   browser SDK served at /_pv/sdk.js and the 'postview' React bindings
skill/                 agent skill served at /skill/SKILL.md
examples/              sample artifacts
docs/                  reference documentation
```

## Rules

- Dependencies point inward: transports (`api`, `content`, `mcpserver`) depend on `service`; `service` depends on ports (`store`, `blob`, `auth`, `appdata`) and `domain`. `domain` depends on nothing.
- Every permission decision goes through `access.Can` inside the service layer. Handlers never decide permissions.
- New extension points are an interface plus a registry. A new implementation should be a new package and one registration line.
- Schema changes are new numbered files in `internal/store/sqlite/migrations/`. Never edit an applied migration.
- Comments only where they add something the code can't say: why, invariants, non-obvious constraints. No narration.
- Errors are returned, not panicked. Use `domain.NewError(domain.ErrX, "user-facing message")` for errors a user should see.
- Prefer the standard library. Add a dependency only when it removes substantial, risky code (SQLite driver, OIDC, esbuild, MCP SDK, Markdown, spreadsheet parsing).

## Commands

```sh
make web     # build the dashboard into web/dist (needed before go build for a usable UI)
make runtime # build the browser runtime into jsruntime/dist (needed for React artifacts and viewers)
make test    # go test ./...
make lint    # go vet, web typecheck and Biome (cd web && npm run format to fix)
make dev     # run locally at http://localhost:8080 with the development sign-in provider
make docker  # build the container image
```
