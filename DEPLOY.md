# Deploying Postview

This guide is written so that you, or a coding agent working for you, can deploy Postview with whatever infrastructure tooling you already use: Docker Compose, Terraform, Pulumi, CDK, Bicep, Helm and so on. It states the **requirements** first, then gives a **reference setup** to translate.

## 1. Requirements

These hold on any platform. A deployment that breaks one of them will lose data or fail in confusing ways.

1. **Exactly one Postview process per data directory.** Postview locks `/data/postview.lock` on start and refuses to run if another process holds it. Don't run replicas. On Kubernetes, use a StatefulSet with `replicas: 1` and the `Recreate` update strategy.
2. **`/data` is a local or block disk.** Examples are AWS EBS, Google Persistent Disk, Azure Managed Disk, a local SSD, or a Kubernetes `ReadWriteOnce` volume backed by one of those. **Never** use a network filesystem: NFS, SMB, AWS EFS, Azure Files and Cloud Storage FUSE can all corrupt SQLite.
3. **Two public hostnames with TLS:**
   - `POSTVIEW_BASE_URL`, for example `https://artifacts.example.com`, serves the dashboard, API and MCP endpoint.
   - `*.POSTVIEW_CONTENT_DOMAIN`, for example `*.example-content.com`, serves each artifact on its own subdomain. Use a domain that is **not** a parent of the base host. A separate registrable domain is best, because it keeps artifact pages fully isolated from the dashboard.

   Both must be reachable from the internet. AI assistants connect to Postview from their vendors' clouds.
4. **The reverse proxy:**
   - passes the original `Host` header
   - sets `X-Forwarded-For` and `X-Forwarded-Proto`
   - does **not** buffer responses, so live updates (server-sent events) stream
   - allows request bodies of at least 100 MB, for uploads
5. **Backups go somewhere that doesn't share the disk's failure domain,** such as an object-storage bucket in another zone or region. Configure them in **Admin → Backups**.

## 2. Configuration

Only a few settings are environment variables. Everything else is configured in the admin panel after first start.

| Variable | Required | Example | Notes |
|---|---|---|---|
| `POSTVIEW_BASE_URL` | yes | `https://artifacts.example.com` | No path |
| `POSTVIEW_CONTENT_DOMAIN` | yes | `example-content.com` | Bare domain; artifacts live at `<slug>.example-content.com` |
| `POSTVIEW_DATA_DIR` | no | `/data` | Default `/data` in the Docker image |
| `POSTVIEW_LISTEN` | no | `:8080` | Public HTTP listener (behind your proxy) |
| `POSTVIEW_INTERNAL_LISTEN` | no | `:8081` | Endpoints for the proxy only (on-demand TLS check). Never expose it publicly |
| `POSTVIEW_SECRET` | no | 64 random hex chars | Signs sessions. If unset, one is generated in the data directory |
| `POSTVIEW_GOOGLE_CLIENT_ID` / `POSTVIEW_GOOGLE_CLIENT_SECRET` | no | | Can also be entered in the setup wizard |
| `POSTVIEW_OFFICE_CONVERTER` | no | `/usr/bin/soffice` | LibreOffice binary for deck previews. Found on `PATH` automatically; `off` disables previews |

## 3. Reference setup: one VM with Docker Compose

This is the cheapest and simplest setup.

**Machine:**
- 2 vCPU and 2–4 GB RAM, which is plenty for hundreds of users.
- A separate SSD block disk of 30 GB or more, mounted at `/srv/postview/data`. Keep it apart from the boot disk so it survives rebuilding the VM.
- A static public IP.
- Inbound TCP 80 and 443 open.

**DNS:** both records point at the static IP.

```
artifacts.example.com      A   <ip>
*.example-content.com      A   <ip>
```

**Files:** copy `deploy/docker-compose.yml`, `deploy/Caddyfile` and `deploy/.env.example` (renamed to `.env`) into `/srv/postview/`, then fill in `.env`.

**Start:**

```sh
cd /srv/postview && docker compose up -d
docker compose logs postview | grep setup
```

The log prints a one-time **setup URL**. Open it to finish setup (§4).

**TLS:** the reference `Caddyfile` issues a certificate for the base host, and an on-demand certificate per artifact subdomain the first time it's visited. Caddy asks Postview's internal endpoint whether a subdomain is a real artifact before issuing, so strangers can't make it request certificates for arbitrary names.

If you expect more than about 50 new artifacts a week, use a wildcard certificate instead to stay inside Let's Encrypt's rate limits. Build Caddy with your DNS provider's plugin (Route 53, Cloud DNS, Azure DNS, Cloudflare and others) and replace `on_demand` with a `dns` challenge. Alternatively, terminate TLS at a cloud load balancer with a managed wildcard certificate (AWS ALB with ACM, a GCP HTTPS load balancer with Certificate Manager) and forward plain HTTP to port 8080.

**Disk snapshots:** turn on your cloud's scheduled snapshots for the data disk, daily is fine, as a second line of defence alongside Postview's own backups.

**Deck previews (optional):** `.pptx` decks are shown as slides when LibreOffice is installed. Build the image with `docker build --build-arg WITH_OFFICE=true .`, which adds about 500 MB. Without it, decks publish as a download with a thumbnail.

**Upgrades:**

```sh
docker compose pull && docker compose up -d
```

Expect a few seconds of downtime. Migrations run automatically on start.

## 4. First-run setup

1. Open the setup URL from the logs. It contains a one-time token, so nobody else can claim a fresh instance.
2. The wizard checks that both hostnames resolve and serve TLS, and that the data directory is writable.
3. **Google sign-in:**
   - In Google Cloud Console → APIs & Services → Credentials, create an **OAuth client ID** of type **Web application**.
   - Add the authorised redirect URI `https://artifacts.example.com/auth/google/callback`, using your base URL.
   - Paste the client ID and secret into the wizard.
4. Optionally enter the email domains whose members may sign in without an invite, for example `example.com`.
5. Sign in with Google. The first account to sign in through the wizard becomes the admin.
6. Share `https://artifacts.example.com/connect` with your team. It explains how to add Postview to Claude, ChatGPT, Codex and other assistants.

## 5. Platform notes

Use any VM or container service that satisfies §1.

| Platform | Use | Avoid |
|---|---|---|
| AWS | EC2 with an EBS gp3 volume; optional ALB with an ACM wildcard certificate; S3 for backups | App Runner, EFS, Fargate task-scoped storage |
| Google Cloud | Compute Engine with a Persistent Disk (balanced); optional HTTPS load balancer with Certificate Manager; Cloud Storage for backups (S3-compatible endpoint with HMAC keys) | Cloud Run, Filestore, Cloud Storage FUSE |
| Azure | A VM with a Managed Disk (Premium or Standard SSD); back up to a second managed disk mounted at `/backups`, or to an S3-compatible bucket (Azure Blob Storage isn't S3-compatible) | Container Apps and Container Instances volumes (Azure Files), App Service storage |
| Kubernetes | StatefulSet, `replicas: 1`, `Recreate`, a `ReadWriteOnce` volume on block storage; ingress with buffering off | `ReadWriteMany` / NFS volumes, more than one replica |
| Fly.io, Railway, Render | One machine with a persistent volume | Horizontal scaling |

## 6. Operating

- **Health:** `GET /healthz` (process up) and `GET /readyz` (database reachable).
- **Logs:** JSON on stderr.
- **Backups:** Admin → Backups sets a schedule and a target: a directory such as the `/backups` volume in the reference compose file, or any S3-compatible bucket (AWS S3, Cloudflare R2, MinIO, Backblaze B2, or Google Cloud Storage with HMAC keys). **Back up now** runs one immediately. With the server stopped, `postview backup` does the same from the command line.
- **Restore:** with the server stopped, run `postview restore --from <target> --data /data`, then start it again. Rehearse this once.
- **Disk space:** Postview refuses new uploads and data writes when free space on `/data` runs low, and shows a warning in the admin panel. Grow the disk before that happens.
