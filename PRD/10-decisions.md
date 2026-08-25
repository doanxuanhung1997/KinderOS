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

---

## ADR-009: API Surface And Identity Architecture

Date: 2026-08-25

Status: Accepted

Context:

`07-api.md` mô tả một service `/api/v1` với `X-School-Id`; `saas-backend-architecture.md` mô tả `identity-api` tách riêng + `preschool-api` với ba group `web/mobile/admin`. Hai kiến trúc khác nhau và chặn Milestone 1 (Foundation).

Decision:

KinderOS MVP dùng **một deployable (Modular Monolith)**. Giữ code-boundary của `saas-backend-architecture.md` nhưng Identity là *module nội bộ*, không deploy riêng. Route chia group `/web-api/v1` (owner/admin, Next.js) và `/mobile-api/v1` (teacher/parent, Flutter). Không có `admin-api` ở MVP (xem ADR-010). JWT verify signature tại chỗ, không gọi identity mỗi request.

Consequences:

- Một service, một transaction boundary, dễ debug cho team nhỏ.
- Middleware chain: `RequestID → Recovery → Logger → Auth → Tenant → Permission`.
- JWT chứa tối thiểu (`sub`, `iss`, `exp`).
- `07-api.md` phải cập nhật: đổi flat `/api/v1` sang route group `/web-api/v1` + `/mobile-api/v1`.
- Có thể tách `identity-api` / `admin-api` thành service riêng ở Phase 2+ mà không phá code boundary.

---

## ADR-010: Tenant Provisioning And Admin/Billing Scope In MVP

Date: 2026-08-25

Status: Accepted

Context:

Onboarding step 1–2 (`05-workflows.md §8`) không có endpoint. Non-goals + ADR-007 loại subscription billing của KinderOS khỏi MVP, nhưng `saas-backend-architecture.md` lại có `admin-api`/`subscription`/`billing` trong khi `06-database.md` không có bảng tương ứng.

Decision:

Tenant provisioning (tạo school + owner đầu tiên) thực hiện bằng **script/CLI nội bộ** do team KinderOS chạy. **Không** có `admin-api`, không bảng subscription/billing/plan trong MVP. Đẩy sang Phase 2/3.

Consequences:

- MVP không chứa domain `subscription`/`billing`/`plan` và không có `admin-api` (thống nhất ADR-007).
- Onboarding = seed script + checklist thủ công.
- Cần tài liệu vận hành ngắn cho quy trình provisioning nội bộ.
- `saas-backend-architecture.md` phải bỏ/hoãn `admin-api` + subscription/billing.

---

## ADR-011: Multi-School Membership And Acting-Role Resolution

Date: 2026-08-25

Status: Accepted

Context:

`school_users` cho phép một user nhiều role/nhiều school, kể cả nhiều role trong cùng school (vừa teacher vừa parent — phổ biến ở mầm non). JWT chỉ chứa `sub`; backend cần biết acting role để enforce Authorization Matrix (`07-api.md §15`).

Decision:

Giữ mô hình multi-school trong DB (`school_users` nguyên trạng). Mỗi request resolve acting context:

- School: từ header `X-School-Id`, luôn verify qua `school_users` (không tin client).
- Role: Web mặc định owner/admin; Mobile gửi acting mode (teacher/parent), verify membership có role đó.
- Data scope theo acting role (teacher → lớp được gán; parent → con được liên kết).

Consequences:

- Tenant middleware trả về `(school_id, membership, acting_role)` đưa vào request context.
- Authorization Matrix enforce theo `acting_role`, không theo "role bất kỳ của user".
- Mobile app phải gửi acting mode rõ ràng (khớp ADR-002).
- Không cần migrate data model khi mở rộng đa trường.
- Bổ sung mục "Acting Role & Tenant Resolution" vào `07-api.md` / `08-system-design.md`.

---

## ADR-012: Timezone Policy — Two Layers (Timestamp vs Business Day)

Date: 2026-08-25

Status: Accepted

Context:

ADR-008 bắt buộc lưu UTC, nhưng nghiệp vụ theo giờ VN (UTC+7). Có hai loại dữ liệu: (1) timestamp cá nhân (`created_at`, `sent_at`, `paid_at`, `occurred_at`...) và (2) ngày nghiệp vụ dùng chung (`attendance_date`, `report_date`, `billing_period`, mốc "hôm nay/tháng này" của dashboard). Neo ngày nghiệp vụ theo timezone từng user sẽ làm hai user khác timezone tính ra ngày khác nhau cho cùng một record dùng chung → vỡ unique `(student_id, attendance_date)` và dashboard sai.

Decision:

Áp dụng mô hình hai lớp:

- **Layer 1 — Timestamp:** lưu UTC (`timestamptz`); khi trả về client convert theo `users.timezone` (thêm cột, default `Asia/Ho_Chi_Minh`).
- **Layer 2 — Ngày nghiệp vụ dùng chung:** neo theo `schools.timezone` (thêm cột, default `Asia/Ho_Chi_Minh`), độc lập với người xem.

Consequences:

- Thêm cột `users.timezone` và `schools.timezone` (default `Asia/Ho_Chi_Minh`) vào `06-database.md`.
- Timestamp: service/repository làm việc với UTC; chỉ convert ở lớp response DTO theo `users.timezone`.
- Ngày nghiệp vụ: mọi tính toán biên ngày/tháng dùng `schools.timezone` qua một helper chung.
- Cột `date` (`attendance_date`, `report_date`) = ngày theo lịch của trường; unique `(student_id, date)` an toàn.
- Test bắt buộc cover ranh giới nửa đêm giờ trường và trường hợp `users.timezone` ≠ `schools.timezone`.
- Bổ sung mục "Time & Timezone" vào `00-context.md` / `08-system-design.md`.

---

## ADR-013: Identity vs Domain Profile — Source Of Truth And Account Lifecycle

Date: 2026-08-25

Status: Accepted

Context:

Teacher và Parent được biểu diễn ở ba nơi (`users`, `school_users`, `teachers`/`guardians`), gây mơ hồ về nguồn chân lý và dễ tạo dữ liệu lệch (teacher không login được, guardian không xem được con).

Decision:

- `users` = identity/đăng nhập toàn hệ thống.
- `school_users` = nguồn chân lý về membership + role.
- `teachers` / `guardians` = hồ sơ nghiệp vụ trong một trường; `user_id` nullable (được phép chưa có tài khoản).
- Login được ⇔ có `users` **và** `school_users(role)`.
- Convert lead tạo `student` + `guardian` (hồ sơ, chưa tạo user); tài khoản parent chỉ tạo khi "mời vào app".
- Dedupe guardian theo `(school_id, phone)` khi convert.

Consequences:

- Luồng "mời phụ huynh/giáo viên" = tạo `users` + `school_users` rồi link vào hồ sơ có sẵn (chi tiết ở ADR-014).
- Access-control của parent suy ra từ `guardians.user_id = current_user` qua `student_guardians`.
- Bổ sung mục "Identity & Account Lifecycle" vào PRD.
- Unique `guardians (school_id, phone)` hỗ trợ dedupe (phối hợp ADR-015).

---

## ADR-014: Authentication Mechanism — Username/Phone + Password

Date: 2026-08-25

Status: Accepted

Context:

Cần chốt cách đăng nhập và kích hoạt account (theo ADR-013). Phương án OTP passwordless từng được cân nhắc nhưng bị loại vì phụ thuộc SMS/Zalo gateway và chi phí mỗi lần đăng nhập.

Decision:

Tất cả user (mọi role: owner, admin, teacher, parent), cả Website lẫn Mobile, đăng nhập bằng `username` hoặc `phone` + `password`. Không dùng OTP trong MVP (có thể bổ sung sau qua ADR mới). Đặt mật khẩu lần đầu bằng **invite link + token**; reset password dùng cùng cơ chế.

Consequences:

- `users.password_hash` bắt buộc với mọi user có quyền đăng nhập.
- Thêm cột `users.username` vào `06-database.md` (identifier phụ bên cạnh `phone`).
- Login endpoint dùng `identifier` (username hoặc phone) + `password` — thống nhất với `07-api.md §2.1`.
- Provisioning/admin tạo `users` + `school_users`; hệ thống sinh invite link để user tự đặt mật khẩu.
- Kênh gửi invite/reset link (Zalo/SMS/thủ công) quyết định ở khâu Integration; luồng đăng nhập MVP không phụ thuộc gateway.

---

## ADR-015: Login Identifier And Phone Uniqueness

Date: 2026-08-25

Status: Accepted

Context:

`users.phone`/`email` nullable, ghi chú "unique nếu dùng làm login". Ở mầm non, cha và mẹ có thể dùng chung một số điện thoại — cần tách giữa *identifier đăng nhập* (phải phân biệt được user) và *phone trên hồ sơ guardian* (có thể trùng).

Decision:

- `users`: unique trên `username` (khi có) và unique trên `phone` (khi dùng làm identifier). Mỗi identifier ⇒ đúng một user.
- `guardians`: `phone` được phép trùng giữa các hồ sơ; dedupe khi convert lead theo `(school_id, phone)`.
- `email` là tùy chọn, không phải identifier chính ở MVP.

Consequences:

- Partial unique index trên `users` cho `username` và `phone` (khi not null), phối hợp soft-delete policy.
- Không đặt unique cứng trên `guardians.phone`; giữ unique `(school_id, student_id, guardian_id)`.
- Luồng "mời app" xử lý case guardian chung số: guardian thứ hai cần username riêng hoặc số riêng để login.
- Cập nhật `06-database.md` ghi rõ ràng buộc unique và ý nghĩa từng identifier.

