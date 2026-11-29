# Postview

**Self-hosted publishing for AI-made artifacts.** Tell your assistant "publish this" and get back a link that only the right people can open. Postview hosts slides, sheets, PDFs and static web apps, plus web apps that have their own live data store.

> **Status: pre-alpha.** This repository is at the planning stage, and nothing is runnable yet. The full design and build plan is in [`PLAN.md`](PLAN.md).

---

## Why

AI assistants now produce real working things: a team task tracker, a launch deck, a pricing sheet, a dashboard. Sharing them is the hard part. Pasting HTML into chat doesn't scale, public hosting isn't appropriate for internal work, and there's nowhere for a small app to keep its data.

Postview is the missing piece, and it runs on your own infrastructure:

- **Works from the assistant you already use.** Claude (desktop, web, Cowork, Code), ChatGPT, Codex, Cursor and VS Code all connect through one MCP URL. Setup is one time and needs no terminal.
- **Small apps get their own data store.** Every artifact can keep live, shared data, such as tasks, votes or form entries, with no backend to write.
- **Access is simple:** public, public with password, internal view-only, or internal with publish rights.
- **It's cheap to run.** One container and one disk. No database server, no queue, no cloud lock-in.

## How it works

```
"Build a task tracker for the team and publish it"
        │
        ▼
 Your assistant ──MCP──► Postview ──► https://tasks.your-artifacts-domain.com
                                       • Google sign-in for your team
                                       • tasks sync live between everyone viewing
                                       • who changed what, and when
```

1. **Connect once.** Paste `https://artifacts.your-company.com/mcp` into your assistant's connector settings and sign in with Google.
2. **Publish.** Ask your assistant to publish an artifact. It picks the type, uploads it, sets the access level and hands you the link.
3. **Iterate.** "Make the chart a bar chart" either overwrites the current version or publishes a new one. Your app's data is kept either way.

## What you can publish

| Type | From |
|---|---|
| Web apps | Single HTML, React (`.jsx` / `.tsx`, compiled for you), or a built site folder |
| Web apps with data | Any of the above, using the built-in data SDK |
| Slides | HTML decks; `.pptx` (download, plus optional PDF conversion) |
| Sheets | `.xlsx`, `.csv` (read-only grid viewer) |
| Documents | PDF, Markdown, images, SVG |

## Apps with their own data

Every artifact can use **live collections**: JSON documents stored on your server, synced to every viewer in real time, and permission-checked on every write.

```js
const me = await postview.me()
const tasks = postview.collection('tasks')

tasks.subscribe(render)                                   // live updates from everyone viewing
await tasks.add({ title: 'Draft launch post', assignee: me.id })
await tasks.update(id, { status: 'done' })                // only this field changes
```

Each artifact's data lives in its own SQLite file, as an append-only change log plus the current state, so you get history and attribution for free. Artifacts that already use Claude's `window.storage` API are intended to work unmodified.

## Access levels

| Level | Anyone with the link | Signed-in members |
|---|---|---|
| `public` | view | view |
| `public_password` | view after password | view |
| `internal_view` | — | view |
| `internal_write` | — | view + publish |

Owners and admins can always manage their artifacts. Each app also declares who may read and write its data, collection by collection.

## Self-hosting

Postview is one Go binary shipped as a Docker image. You need:

- a small VM (2 vCPU, 2–4 GB RAM) with an SSD block disk for `/data`
- two DNS names: one for the app (`artifacts.example.com`) and a wildcard for artifacts (`*.example-usercontent.com`), so each artifact runs on its own isolated origin
- a Google OAuth client for sign-in

Then `docker compose up -d`, open the setup URL printed in the logs, and configure everything else in the admin panel: members, allowed domains, defaults, limits, backups and the audit log.

`DEPLOY.md` (coming in milestone M0) is written so a coding agent can translate it into Terraform, Pulumi, CDK, Bicep, Helm or plain Compose.

## Roadmap

| Milestone | Scope |
|---|---|
| M0 | Skeleton: server, storage, Docker image, deploy guide |
| M1 | Google sign-in, members, access rules |
| M2 | Publish and serve, versions, dashboard |
| M3 | MCP for Claude, ChatGPT, Codex; Connect page |
| M4 | Live collections data store |
| M5 | Slides, sheets and PDF viewers |
| M6 | Admin panel, audit log, backups |
| M7 | v0.1 release |

See [`PLAN.md`](PLAN.md) for the full specification.

## Contributing

The project is just starting. Issues and design discussion on [`PLAN.md`](PLAN.md) are very welcome. Contribution guidelines will land with M0.

## License

[Apache-2.0](LICENSE)
