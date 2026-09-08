# KinderOS System Design

## 1. High-level Architecture

KinderOS gồm:

- Website Admin: Next.js.
- Mobile App: Flutter.
- Backend API: Go REST API.
- Database: PostgreSQL.
- Cache/Queue: Redis.
- Background Worker: Go worker.
- Object Storage: Google Cloud Storage hoặc S3-compatible.
- Notification: Firebase Cloud Messaging, OneSignal future.
- AI: OpenAI API, pgvector future for knowledge base.

## 2. Logical Components

```text
Website Admin  --->  Go REST API  ---> PostgreSQL
Mobile App     --->       |        ---> Redis
                           |        ---> Object Storage
                           |        ---> Background Worker
                           |        ---> OpenAI
                           |        ---> Notification Provider
```

## 3. Backend Responsibilities

Go Backend owns:

- Authentication.
- Authorization.
- Tenant isolation.
- Business rules.
- REST API.
- Database transactions.
- AI orchestration.
- Notification event creation.
- File upload coordination.

Frontend must not:

- Decide tenant access.
- Calculate invoice status independently.
- Send AI output without backend audit.
- Bypass role rules.

## 4. Multi-tenant Design

Phase 1 uses shared DB and shared schema.

Tenant context:

- Request includes `X-School-Id`.
- Auth middleware validates user membership.
- School context is stored in request context.
- Repositories require `school_id` for all business queries.

Risk controls:

- Integration tests for tenant isolation.
- Composite indexes with `school_id`.
- Audit logs include `school_id`.
- Background jobs store `school_id`.

## 5. Authentication And Authorization

Authentication:

- Access token short-lived.
- Refresh token longer-lived.
- Password login for MVP.
- OTP can be added later.

Authorization:

- Role-based access control.
- Additional resource scope checks:
  - Teacher can access only assigned classes.
  - Parent can access only linked children.

## 6. Data Flow Examples

### 6.1 Teacher Attendance

1. Flutter calls `POST /mobile/teacher/classes/{class_id}/attendance`.
2. API validates teacher role.
3. API validates teacher assigned to class.
4. API upserts attendance records in transaction.
5. API updates dashboard-readable data through direct query or cached summary.
6. Response returns updated counts.

### 6.2 AI Daily Report

1. Teacher creates daily report inputs.
2. API stores structured data.
3. Teacher requests AI draft.
4. API builds prompt from structured fields.
5. API calls OpenAI.
6. API stores AI request and output.
7. Teacher reviews draft.
8. Teacher sends report.
9. API creates timeline item.

### 6.3 Tuition Payment

1. Admin records payment.
2. API validates invoice belongs to school.
3. API inserts payment.
4. API recalculates invoice paid amount and status in transaction.
5. API creates audit log.
6. Parent invoice view reflects updated status.

## 7. Background Jobs

Phase 1 jobs:

- Invoice overdue status update.
- Tuition reminder scheduling.
- Notification dispatch.
- Media cleanup for abandoned uploads.
- AI request retry if transient failure.

Redis can be used for queueing initially. If job needs become complex, move to a dedicated queue system later.

## 8. File Storage

Use object storage for:

- School logo.
- Teacher-uploaded photos.
- Attachments future.

Upload strategy:

- API creates signed upload URL.
- Client uploads directly to storage.
- Client confirms upload.
- API creates `media_assets` record.

Access:

- Parent photos should not be public by default unless URLs are signed or access-controlled.
- MVP may use signed URLs with expiration.

## 9. AI Architecture

AI features in Phase 1:

- Daily report draft.
- Announcement rewrite.

AI service responsibilities:

- Build feature-specific prompts.
- Call OpenAI.
- Store audit in `ai_requests`.
- Return draft only.

AI guardrails:

- No automatic send.
- No autonomous business decisions.
- No fee/payment/policy changes.
- Use Vietnamese tone suitable for kindergarten parents.

Future:

- AI Chat with knowledge base.
- pgvector for school-specific documents.
- Human handoff for uncertain parent questions.

## 10. Notification Design

Notification is event-driven.

Events:

- Daily report sent.
- Announcement sent.
- Invoice reminder.
- Leave request submitted.

Flow:

1. Business action creates notification event.
2. Worker dispatches push notification.
3. Notification status is stored for retry/debug.

MVP can show in-app notifications first and add push after Firebase setup.

## 11. Deployment

Target deployment:

- Docker images for API, worker, web.
- PostgreSQL managed service if possible.
- Redis managed service if possible.
- Object storage managed.
- Kubernetes in later phases.

Phase 1 can start with:

- Docker Compose for staging/demo.
- Simple container hosting for API and Web.
- Managed PostgreSQL.

## 12. Observability

Minimum:

- Structured logs.
- Request ID.
- School ID in logs where safe.
- Error tracking.
- Basic metrics.

Important metrics:

- API latency.
- Error rate.
- Login failures.
- AI request count and failure rate.
- Notification delivery failures.
- Background job failures.

## 13. Security

Required:

- HTTPS only.
- Password hashing with strong algorithm.
- JWT secret rotation plan.
- Role checks on every endpoint.
- Tenant isolation tests.
- Audit logs for sensitive actions.
- Signed URLs for private media.

Sensitive data:

- Children information.
- Parent phone numbers.
- Health notes.
- Tuition/payment data.

Security posture:

- Treat child data as highly sensitive.
- Avoid exposing unnecessary fields in API.
- Log IDs and metadata, not private content.

## 14. Scalability

Phase 1 target:

- 5 schools.
- Up to 1,000 students total.
- Daily attendance and reports.

Phase 2 target:

- 20 to 30 schools.
- More notifications and media.
- AI Chat.

Phase 3 target:

- 100+ schools.
- Stronger queueing, analytics, billing, API.

Scale strategy:

- Optimize queries by `school_id`.
- Add indexes based on real query plans.
- Use background jobs for slow work.
- Keep media out of database.
- Add caching for dashboard only when needed.

## 15. Environments

Recommended:

- local.
- staging.
- production.

Each environment needs:

- Separate database.
- Separate storage bucket.
- Separate Redis.
- Separate OpenAI keys.
- Separate notification config.

## 16. Time And Timezone (ADR-012)

Hệ thống dùng mô hình 2 lớp để xử lý thời gian:

- **Layer 1 — Timestamp** (`created_at`, `updated_at`, `sent_at`, `paid_at`, `occurred_at`, `appointment_at`...): lưu UTC (`timestamptz`); convert sang `users.timezone` ở lớp response DTO khi trả về client. Service/repository luôn làm việc với UTC.
- **Layer 2 — Ngày nghiệp vụ dùng chung** (`attendance_date`, `report_date`, `billing_period`, và mốc today/this-month của dashboard): neo theo `schools.timezone` (default `Asia/Ho_Chi_Minh`), độc lập với người xem. Dùng một helper chung để tính biên ngày/tháng — không dùng UTC thuần, không dùng `users.timezone`.

Lý do tách lớp: ngày nghiệp vụ là giá trị dùng chung cho cả trường; nếu neo theo timezone từng user, hai user khác timezone sẽ tính ra ngày khác nhau cho cùng một record → vỡ unique `(student_id, attendance_date)` và dashboard "đi học hôm nay" không xác định.

## 17. Deployment Topology (ADR-009 / ADR-010)

- Một deployable duy nhất `preschool-api` (Modular Monolith). Identity là module nội bộ, verify JWT signature tại chỗ — không có `identity-api` riêng và không gọi identity mỗi request.
- Route group: `/web-api/v1` (owner/admin) và `/mobile-api/v1` (teacher/parent); auth dùng chung `/identity-api/v1`.
- **Không** có `admin-api` và **không** có subscription/billing trong MVP. Provisioning school/owner đầu tiên bằng script/CLI nội bộ.

