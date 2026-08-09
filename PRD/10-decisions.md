# KinderOS Decisions

This document records important product, architecture, and business decisions for KinderOS.

Format:

- Decision ID.
- Date.
- Status.
- Context.
- Decision.
- Consequences.

Statuses:

- Proposed.
- Accepted.
- Superseded.

---

## ADR-001: Build KinderOS As Vertical SaaS For Kindergartens

Date: 2026-07-25

Status: Accepted

Context:

KinderOS targets small private kindergartens in Vietnam. These schools currently use Excel, notebooks, Facebook, Zalo, and Google Drive for daily operations.

Decision:

KinderOS will be built as a vertical SaaS for kindergarten management, not as a generic school management system, generic CRM, or ERP.

Consequences:

- Product language, workflows, database, and UI should be specific to kindergarten operations.
- Features for unrelated industries are out of scope.
- The product can be simpler and more opinionated.

---

## ADR-002: Use One Mobile App For Teacher And Parent

Date: 2026-07-25

Status: Accepted

Context:

Teachers and parents both need mobile access, but maintaining separate apps would increase development and release overhead.

Decision:

KinderOS will use one mobile app. After login, the app chooses Teacher Mode or Parent Mode based on the user's role. If the user has multiple roles, the app shows role selection.

Consequences:

- Shared authentication and release process.
- Role-based navigation is required.
- Teacher and Parent experiences must remain separate after role selection.

---

## ADR-003: Website Is For Admin Users Only

Date: 2026-07-25

Status: Accepted

Context:

Owners and office admins need tables, filters, reports, and management workflows. Teachers and parents need simple daily mobile workflows.

Decision:

Website Admin is for owner and office admin roles. Teacher and parent experiences are mobile-first.

Consequences:

- Website can focus on operational management.
- Teacher workflows stay simple.
- Parent workflows stay focused on child information.

---

## ADR-004: Every Business Table Must Have school_id

Date: 2026-07-25

Status: Accepted

Context:

KinderOS is a multi-tenant SaaS. Data from one school must never leak into another school.

Decision:

Every business table must include `school_id`. All business queries must operate within a school context.

Consequences:

- Backend middleware must validate `X-School-Id`.
- Repository queries must include `school_id`.
- Database indexes should commonly start with or include `school_id`.
- Tenant isolation tests are required.

---

## ADR-005: Use Shared Database, Shared Schema For Phase 1

Date: 2026-07-25

Status: Accepted

Context:

Phase 1 targets the first 5 schools. The product needs simple deployment and migration while preserving tenant isolation.

Decision:

Use one PostgreSQL database with shared schema and tenant isolation through `school_id`.

Consequences:

- Easier deployment and operations.
- Lower infrastructure complexity.
- Strong application-level tenant isolation is mandatory.

---

## ADR-006: AI Is Assistive Only

Date: 2026-07-25

Status: Accepted

Context:

AI can create value by writing and summarizing, but business decisions involving children, tuition, policy, or payment must remain human-controlled.

Decision:

AI will only be used for Daily Report, Parent Chat, Announcement, and future summarization. AI creates drafts or suggestions; humans review and send.

Consequences:

- AI must not automatically send parent-facing content in MVP.
- AI must not change tuition, attendance, payment, or policy data by itself.
- AI outputs should be audited.

---

## ADR-007: No ERP, Payroll, Warehouse, Camera AI, Face Recognition, Or GPS In MVP

Date: 2026-07-25

Status: Accepted

Context:

Small private kindergartens need daily operations first. ERP-like scope would slow down product-market validation.

Decision:

MVP excludes ERP, payroll, accounting, warehouse, camera AI, face recognition, and GPS bus tracking.

Consequences:

- Tuition remains invoice/payment tracking, not accounting.
- Teacher records do not become payroll.
- Inventory and camera workflows are deferred.

---

## ADR-008: Use UUID, UTC, Soft Delete, Audit Log, And Pagination

Date: 2026-07-25

Status: Accepted

Context:

KinderOS stores sensitive operational data about children, parents, tuition, and school activities. Data consistency and traceability matter.

Decision:

The system will use UUID primary keys, UTC timestamps, no hard delete for important business data, soft delete where appropriate, audit logs for sensitive changes, and pagination for list APIs.

Consequences:

- Tables should include `created_at` and `updated_at`.
- Sensitive tables should support audit trails.
- API list endpoints must support pagination.

