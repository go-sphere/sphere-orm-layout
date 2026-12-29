# AI Agent Guide

## Layout Profile

This layout uses Protobuf/Buf, generated HTTP handlers on stdx (net/http),
`go-sphere/protent` (tables defined in proto3), Silk (a lightweight alternative to
Wire), Swagger, and SQLite. It demonstrates a minimal JWT-verified admin CRUD
API: it only validates signed JWTs and has no login endpoint, token issuance,
or role checks—add those (or see `sphere-layout`'s dash server) before
production use. It does not include the dashboard, Ent, Telegram, WeChat, or
deployment scripts.

## Ownership and Extension

Read `.sphere/layout.json` before modifying files. Never hand-edit generated
paths. Treat mixed paths as three-way merge seams and assume every unclassified
path is project-owned.

Add contracts under `proto/<domain>/v1` (table messages belong in the
handwritten `proto/dbpb/dbpb.proto`), business logic under
`internal/biz/<domain>`, and service implementations under
`internal/service/<domain>`. `internal/pkg/database/db` is generated from the
table messages. A missing row is an `*protent.NotFoundError`, which the error parser
in `internal/pkg/httpsrv` answers with 404; map it in the service layer for an
error code of your own (see `internal/service/api/admin.go`). Product logic must
not be added to layout-owned CI, generation, app-bootstrap, or HTTP-adapter
files.

Queries return sensitive columns. Clear them with the generated `Redact` before
returning a message. `internal/pkg/respond`, which the generated handlers use, is
the safety net; it does not cover handlers written by hand, or logs.

See `docs/LAYOUT_CONTRACT.md` for the complete authoring and synchronization
protocol, including legacy-project adoption and conflict handling.

## Workflow

Targets that every layout has are in `scripts/make/*.mk`, which the `Makefile`
includes. Those files are layout-owned: put targets of the project in the
`Makefile`, and set a variable above its include lines to replace a default.

- `make gen/all` regenerates Proto, database client, Swagger, and Silk (`wire_gen.go`) outputs.
- `make test` runs Go tests.
- `make lint` checks Go and Buf without rewriting files.
- `make check` verifies dependencies, formatting, lint, and tests.
- `make codegen-check` compares generated `api/**` with the tracked
  `codegen.sha256` baseline; refresh it with `make codegen-baseline` after
  Proto changes or a generator bump in `codegen.versions`, and commit it.
- `make build` builds the application.

After changing constructors, provider sets, Proto, or table messages, regenerate
before testing. Delivery requires `make check`, `make build`, and review of all
tracked generated changes.
