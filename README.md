# KinderOS

Operating System for Kindergarten — a vertical SaaS for small private
kindergartens in Vietnam. See `PRD/` for product docs and `PRD/10-decisions.md`
for accepted architecture decisions (ADRs).

## Backend (`preschool-api`)

One Go deployable — a **Modular Monolith** (ADR-009). Identity is an in-process
module (no separate `identity-api`); there is no `admin-api` in MVP (ADR-010).
Two route groups share the same domain services:

- `/web-api/v1` — Website Admin (owner/admin, Next.js)
- `/mobile-api/v1` — Mobile app (teacher/parent, Flutter)

### Layering

```
Controller (web_api | mobile_api)   HTTP only; per-client DTOs
        │
        ▼
Domain Service                      business rules; no SQL/pgx
        │
        ▼
Repository Interface                contract (domain package)
        ▲
        │
Postgres Repository                 the only layer touching SQL (pgx)
        │
        ▼
PostgreSQL
```

Request middleware chain: `RequestID → Recovery → Logger → Auth → Tenant → Permission`.
Tenant middleware resolves `(school_id, acting_role)` from `X-School-Id` +
membership (`school_users`), never trusting the client body (ADR-011).

### Project structure

```
cmd/api/                 composition root (constructor injection, §22)
internal/
  config/                env configuration
  appctx/                request-scoped user/tenant/role context
  httpx/                 shared error + pagination envelopes (07-api.md §3-4)
  middleware/            request_id, recovery, logging, auth, tenant, permission
  infrastructure/        database (pgx + tx), redis, storage, notification, ai
  domain/                one package per business resource
    identity/            token verify + membership (source of truth, ADR-013)
    school/              ← reference vertical slice (model/repo/service)
    student/ guardian/ teacher/ class/ attendance/ daily_report/
    tuition/ payment/ lead/ announcement/ leave_request/
  controller/
    web_api/ mobile_api/
  repository/postgres/   SQL implementations of the domain repositories
migrations/              SQL migrations (golang-migrate format)
sql/                     sqlc queries/schema
```

`school` is fully implemented end-to-end as the pattern to copy; other domains
are scaffolded with package docs.

## Getting started

```bash
cp internal/config/dev/.env.example internal/config/dev/.env   # prod: internal/config/prod/
make up            # postgres + redis + api via docker compose
# or run locally against your own postgres/redis:
make migrate-up    # requires golang-migrate
make run
curl localhost:8080/healthz
```

## Conventions

UUID PKs · UTC storage · timezone two-layer model (ADR-012) · soft delete for
important data · audit logs for sensitive changes · pagination on list APIs ·
every business table scoped by `school_id` (ADR-004).

## Tooling

- Go 1.27 · Gin · pgx/v5 · sqlc (no ORM) · Redis
- `make tidy | fmt | vet | test | sqlc | build`
