# Panel ↔ mieru version compatibility

Each panel release pins one mieru/mita version: the Docker image ships that
`mita` daemon, and the panel's gRPC stubs are generated from the same module
(single source of truth is `go.mod`; `make check-version` keeps the Dockerfiles
and `.env.example` in sync).

For split deployments (`--no-supervise` with an external `mita`), run the
matching mieru version from this table. Nearby versions usually work — the
appctl API has no formal stability guarantee, but changes are rare — the
pinned pair is what each release is tested against.

| Panel | mieru / mita | Notes |
|-------|--------------|-------|
| v1.1.3 | v3.35.0 | Adds low entropy mode (Advanced page) |
| v1.1.2 | v3.34.1 | |
| v1.1.0 – v1.1.1 | v3.34.0 | |
| v1.0.0 – v1.0.6 | v3.34.0 | |

Clients: any mieru-protocol client works regardless of panel version, but
features negotiated by config need matching client versions — e.g. low
entropy mode requires clients on mieru 3.35.0+ when enabled on the server.

Bumping the pinned version: `scripts/update-mieru.sh vX.Y.Z` (see the script
header and `docs/DEVELOPMENT.md` for the re-verification steps), then add a
row here.
