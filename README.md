# CodexKeeper

[简体中文](README.zh.md)

A standalone Codex and Claude usage dashboard for CodexProxy, based on
[CPA Usage Keeper](https://github.com/Willxup/cpa-usage-keeper).
The original dashboard design, charts, light/dark themes and responsive layout are preserved.

## Scope

- Overview, realtime monitoring, analysis, request details and exports.
- Tokens, cache usage, latency, failures and estimated costs.
- Codex / Claude OAuth accounts and native API key credentials, with names and aliases.
- Native quota and subscription information, Codex / Claude quota history.
- One administrator password, session management, SQLite storage and backups.

Removed: community/local leaderboards, ranking submission and profiles, API Key user
login and separate user pages, non-native provider integrations, legacy queue-key
probing and HTTP ingestion fallback. A Claude/GPT model routed through another
provider is not treated as native Claude/Codex usage.

This fork reads the current CodexProxy management protocol. It does not add a
module to CodexProxy. Pricing catalogs remain generic data sources; only native
OpenAI/Anthropic model families have special price-selection rules.

## Interactive read-only Keeper

The optional viewer uses the original overview, realtime, analysis, request and
credential pages. Everyone with access sees the same node-wide activity,
including model, time, tokens, estimated cost and masked accounts. Use only for
readers trusted with these statistics. Cached quota may be stale or unavailable.
The viewer cannot refresh it, change settings, access raw logs or export data.

1. Choose an unused unprivileged port for `CUSTOMER_VIEW_PORT`. Set
   `CUSTOMER_VIEW_TOKEN` to 32 random bytes encoded as 64 lowercase hex digits.
   In the private environment file, set `CUSTOMER_VIEW_PASSWORD_HASH` to a
   single-quoted bcrypt hash of a separate viewer password (at most 72 bytes).
   Keep it distinct from all management credentials. Leaving the port empty
   disables the listener.
2. Proxy a dedicated HTTPS origin to this port on `127.0.0.1`. Preserve the
   original Host and the viewer cookie, strip Authorization, replace
   `X-Keeper-View` with the private token and `X-Keeper-Client` with the peer
   address. Disable caching. Keep the admin listener private. When migrating,
   verify anonymous data requests return 401 before removing HTTP Basic Auth.
   Restore gateway authentication before downgrading to the previous viewer.
3. Readers sign in with the password alone. Host-only sessions last up to
   seven days and end on logout or service restart. Test the masked account
   list at `/auth-files` and verify `/settings` returns 404. Site navigation
   links are supported only by the optional static snapshot.

### Optional shared sign-in

Set `KEEPER_UNIFIED_LOGIN=true` to use one password form at the root of the
HTTPS site above. The server selects the role. Readers see masked data only.
Administrators use the existing `LOGIN_PASSWORD_HASH` or `LOGIN_PASSWORD`
and retain their configured session lifetime. A password matching both roles
is rejected. Test both roles with distinct passwords.

Enable admin authentication, configure all three viewer settings above and
disable static snapshots. Preserve request methods, Host and cookies, replace
the internal headers and disable caching. Only `/healthz` under `APP_BASE_PATH`
remains on `APP_PORT`. Remove the old public admin route. Sign in again after
the switch, and sign out before changing roles. Disabling the option restores
the original admin listener, so check its network exposure before rollback.

## Independent read-only customer board

Set `CUSTOMER_BOARD_DIR` to an existing, dedicated absolute directory to generate
`keeper-status.html` every 30 seconds. The default is off. On Unix the output is
0640. Give the static reader group read access through a dedicated setgid folder.
An optional `CUSTOMER_BOARD_SITES` list of space-separated HTTPS origins adds
visible navigation links. A link is followed only on click.

Serve that single file on a separate HTTPS site with its own access controls
and `Cache-Control: private, no-store`. Deny other paths. Keep admin credentials,
the management site, exports and the data directory private. Failed refreshes
leave the last good file with its generation time. When retiring the board,
remove the site and the published file as well as disabling generation.

Every reader sees the same node-wide totals, including shared usage. Use a
different solution when readers must be isolated by customer or channel.
Active native accounts have local numbers, last known plans, a five-hour
activity view with ten-minute buckets, success rates and lifetime tokens.
Accounts are grouped by provider. Recognized OAuth addresses show at most
three leading characters and the domain, e.g. `abc***@gmail.com`. At least one
character is hidden and plus tags are removed. Unrecognized names, full
emails, aliases, keys, file names and request records are never rendered.
No extra collector, customer API, new login role or cross-node sync is needed.

Selected [v2.2.2 changes](https://github.com/Willxup/cpa-usage-keeper/releases/tag/v2.2.2)
improve Escape handling and modal focus. Two nullable identity columns keep
the latest Claude plan from existing active checks. This is a last observation,
not proof of entitlement. No additional calls are scheduled.

## Connect to CodexProxy with Docker

Use one Keeper collector per CPA instance. Enable `usage-statistics-enabled: true`
in CodexProxy, allow management access from its Docker network, and use its
management key (not a client inference key).

```sh
cp .env.example .env
# Set CPA_MANAGEMENT_KEY and a private LOGIN_PASSWORD in .env.
# Set CPA_DOCKER_NETWORK if the existing Docker network has another name.
docker compose --project-directory . -f deploy/docker-compose.example.yml up -d --build
```

The example joins the existing `sub2api-production_default` network and contacts
CodexProxy at `cpa:8317`. Change the service DNS name/port if needed. It builds this
fork locally; it does not pull the upstream Keeper image. Persist `./data`.
Use a fresh data directory for this fork; historical Keeper import is not included.
Existing databases are not purged, and historical schema migrations remain for
safe upgrades, so a reused database can still contain earlier provider data.

No domain is required for collection. The UI binds to host loopback port 8080 by
default. Use an SSH tunnel for private access or reverse-proxy it with HTTPS for
remote browser access. A dedicated hostname is optional. For a `/keeper` subpath,
set `APP_BASE_PATH=/keeper` and preserve that prefix in the reverse proxy. Set
`CPA_PUBLIC_URL` to the browser-facing CPA address for the Back to CPA link.
A normal HTTP reverse proxy does not forward the RESP stream: keep
`REDIS_QUEUE_ADDR=cpa:8317` on the internal Docker network.

To use the same administrator password as CodexProxy without storing its plaintext, leave `LOGIN_PASSWORD` empty and set `LOGIN_PASSWORD_HASH` to its bcrypt `remote-management.secret-key`. Single-quote the hash in `.env` to preserve `$` characters. Configure exactly one password option. This copies the current password hash; later CPA password changes must be applied to Keeper separately.

Administrators can view and download existing CPA request logs by setting
`CPA_REQUEST_LOG_ACCESS_ENABLED=true` (default `false`). CPA must retain the
corresponding logs; they may include request and response content.

## Collection and reliability

Keeper subscribes to `usage`, drains the fixed `usage` backlog with `LPOP`, and
repeats this sequence on reconnect. Supported events are persisted to a SQLite
inbox before aggregation; consumed batches are retried on database write failure.
`REDIS_QUEUE_RETRY_INTERVAL` sets the initial retry delay (default 1s).
The upstream stream has no durable acknowledgement: a process crash between
receiving an event and writing it can still lose that event. Error events are
live-only and have no backlog. Keep the collector running.

## Selective upstream sync

Selectively adapted relevant changes through upstream [v1.15.11 (`71a41cc2`)](https://github.com/Willxup/cpa-usage-keeper/commit/71a41cc2d1cce8d75b42473adf31f2616ad8085e), retaining the Codex / Claude scope. Deferred and excluded items are recorded in [the sync ledger](docs/upstream-sync.md):

- Quota refresh failures replace older successful snapshots; delayed cache reads cannot overwrite newer manual results.
- Request details show stream metadata when available, preserve unknown mode when absent, and expose complete endpoints in accessible tooltips. User-Agent values can be copied without truncation.
- Total-only native Codex usage retains its reported total without inventing input/output tokens or charging for an unknown breakdown. This applies to newly ingested events; historical records are not backfilled.

- Claude response-header quota updates and 5-hour / 7-day history, including partial-window merging and Max 5x / 20x subscription labels. History accumulates from new observations; earlier periods are not reconstructed.
- Codex subscription expiry lookup and updated Codex / Claude request headers.
- Claude quota reset grants, when offered by the upstream account, with explicit selection and confirmation before use.
- Unified credential editing, focus restoration and provider-filter links. Priority editing is available only for native authentication files; API key credentials retain alias and status editing because the current CodexProxy API does not support priority writes.
- Stacked token charts, token-share ribbons and realtime latency scatter, plus lower-overhead metadata sync and latency aggregation.

The current Usage Distribution layout remains unchanged. Execution/session-node metadata storage is deferred until the supported CodexProxy provides those fields; collection continues to accept its current request-ID payloads.

The v2.0.0 and v2.0.1 releases have also been reviewed. Two independent fixes are
backported: deferred modal focus no longer overrides a field already focused by
validation, and UTC fractional-second events on the 90-day cutoff stay in the hot
table. This is not a v2 upgrade: persisted pricing, historical rebuilds, CPA v8
management, OIDC, renamed routes and new chart interactions are not adopted.
See the ledger for the individual decisions and validation limits.

Further selective fixes from v2.0.2 preserve explicit Codex header limit-state
recovery without accepting older flags over newer refreshes, prevent stale
metadata snapshots from undoing successful credential mutations, and share
exact request-endpoint display aliases between both request lists. Raw endpoints
and exports stay unchanged. v2.0.3 has been reviewed without adopting its optional
layout changes, third-party identity discovery or unsupported metadata fields.

Four independent fixes from v2.1.0 are selectively backported: credential dialogs
restore focus when their opener disappears, health tooltip arrows align with the
edge buckets, provider icons reject inherited object names, and API key listing
honors caller cancellation while waiting for SQLite. The existing credential
layout, pricing and collection protocol are retained. Request details poll every 10 seconds on the first page. Later pages refresh manually.

v2.1.1 has also been reviewed. Its independent idle-health color fix is
backported: empty buckets follow the existing light/dark theme, while success,
warning and failure colors remain unchanged. SIWC still awaits metadata from
the supported CodexProxy; the existing polling and credential layout are retained.

Selective fixes from v2.1.2/v2.2.0 protect awaited credential refreshes and quota
inspection results, exclude failed-only local models from pricing suggestions,
honor pricing-query cancellation, preserve fine-tuned model IDs after whitespace
in channel prefixes, and retain the primary quota observation time and newer
response-header observations. Historical totals, pricing, layout and polling
remain unchanged; the ledger records each decision.

v2.2.1 has been selectively reviewed. Native quota client headers are updated,
and reset confirmations stay inside narrow viewports and contain keyboard focus.
Set `HIDE_API_KEY_PLAINTEXT=true` and restart to omit plaintext keys from API Key
Settings and hide reveal/copy controls; masked keys and alias editing remain.
This option defaults to false and does not encrypt SQLite storage or backups.
Ranking and entrance animations remain excluded. Dependency upgrades await the
required container validation; see the ledger for the exact reviewed boundary.

Overview trends stay visible during refreshes of the same query. Changing the API key or time range clears the previous values. Calendar-day charts use the project time zone and distinguish repeated clock times by UTC offset. Price previews prefer first-party and official cloud offers for recognized native models, with OpenRouter and Vercel as fallbacks. Models offered only by unknown resellers, subscriptions or local runtimes need a manual price. Historical cost estimates use the currently saved prices.

Existing databases receive a backed-up migration that reduces stored latency scatter samples from at most 2,500 to 1,000 per bucket. Counts, maximums and percentile sketches are preserved. The realtime API now returns latency scatter data in place of the old response distribution; update external consumers together with Keeper.

`USAGE_RAW_RETENTION_DAYS=0` keeps archived request details indefinitely. Values of 90 or more enable expiry of archive rows by request time; the hot table retains 90 local calendar days. Aggregated history and backup retention are independent. Deleted details cannot be used for later recalculation. Invalid values below 90 fall back to permanent retention with a warning.

## Develop and verify

Requires Go 1.26+, a C compiler for SQLite/CGO, and Node.js 24.

```sh
npm --prefix web ci
npm --prefix web run build
go run ./cmd/server --env .env --host 127.0.0.1

go test ./cmd/... ./internal/...
go build -o /tmp/codexkeeper ./cmd/server
npm --prefix web run typecheck
npm --prefix web run lint
npm --prefix web test
```

On Node.js 26, run tests with
`NODE_OPTIONS=--no-experimental-webstorage npm --prefix web test` to prevent Node's
native localStorage from conflicting with the existing happy-dom test environment.

The Go module name and internal binary name remain `cpa-usage-keeper` to avoid
unnecessary import/build churn. The project URL and update checks point to
[vpromise/CodexKeeper](https://github.com/vpromise/CodexKeeper).

## License

MIT. Original work by CPA Usage Keeper contributors; see [LICENSE](LICENSE).
