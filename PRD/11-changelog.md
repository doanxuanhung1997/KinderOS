# KinderOS Changelog

This document tracks important product and documentation changes over time.

## 2026-07-25

### Added

- Created initial documentation structure under `docs`.
- Added `00-context.md` as the first file for AI and contributors to read.
- Added `01-vision.md` with product vision, target customer, product principles, MVP definition, non-goals, and success metrics.
- Added `02-prd.md` with personas, product scope, MVP requirements, constraints, and Phase 1 definition of done.
- Added `03-user-journey.md` with owner, admin, teacher, parent, and cross-role journeys.
- Added `04-features.md` with P0, P1, and P2 feature definitions.
- Added `05-workflows.md` with admissions, attendance, daily report, tuition, announcement, leave request, and onboarding workflows.
- Added `06-database.md` with multi-tenant PostgreSQL data model.
- Added `07-api.md` with REST API principles, endpoint groups, error format, pagination, and authorization matrix.
- Added `08-system-design.md` with high-level architecture, backend responsibilities, multi-tenant design, AI, notification, storage, deployment, observability, and security.
- Added `09-roadmap.md` with Phase 0, Phase 1, Phase 2, Phase 3, milestones, success criteria, risks, and next documentation steps.
- Added `10-decisions.md` to record product and architecture decisions.
- Added `12-todo.md` to track current work and next priorities.

### Changed

- Renamed documentation indexes after adding context:
  - `00-vision.md` -> `01-vision.md`
  - `01-prd.md` -> `02-prd.md`
  - `02-user-journey.md` -> `03-user-journey.md`
  - `03-features.md` -> `04-features.md`
  - `04-workflows.md` -> `05-workflows.md`
  - `05-database.md` -> `06-database.md`
  - `06-api.md` -> `07-api.md`
  - `07-system-design.md` -> `08-system-design.md`
  - `08-roadmap.md` -> `09-roadmap.md`

### Decisions

- KinderOS is a vertical SaaS for small private kindergartens in Vietnam.
- Product stage is Product Design.
- Website is for Admin users.
- One Mobile App supports Teacher Mode and Parent Mode.
- Backend uses REST API, Go, PostgreSQL, Redis.
- Mobile uses Flutter.
- Web uses NextJS.
- Every business table must have `school_id`.
- AI is assistive only.
- MVP excludes ERP, payroll, warehouse, camera AI, face recognition, and GPS.

