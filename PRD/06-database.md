# KinderOS Database Design

## 1. Database Principles

KinderOS dùng PostgreSQL làm primary database.

Nguyên tắc bắt buộc:

- Mọi bảng nghiệp vụ phải có `school_id`.
- Không query dữ liệu nghiệp vụ nếu không có school context.
- Dữ liệu quan trọng cần `created_at`, `updated_at`.
- Các thay đổi nhạy cảm nên có audit log.
- Không xóa cứng dữ liệu nghiệp vụ quan trọng nếu có liên kết lịch sử.

## 2. Multi-tenant Strategy

Phase 1 dùng shared database, shared schema, tenant isolation bằng `school_id`.

Lý do:

- Đơn giản vận hành.
- Dễ scale cho 5 đến 100 trường đầu.
- Dễ chạy migration.
- Phù hợp đội nhỏ.

Yêu cầu:

- Tất cả primary queries filter theo `school_id`.
- Unique constraint cần scope theo `school_id` khi phù hợp.
- API middleware xác định school context.
- Test cần kiểm tra không leak dữ liệu giữa school.

## 3. Naming Conventions

- Table name: plural snake_case, ví dụ `students`.
- Primary key: `id` UUID.
- Tenant key: `school_id` UUID.
- Timestamp: `created_at`, `updated_at`, optional `deleted_at`.
- Status: text enum ở application layer hoặc PostgreSQL enum nếu ổn định.

## 4. Core Tables

### 4.1 schools

Purpose: tenant chính.

Fields:

- id UUID PK.
- name text not null.
- logo_url text.
- address text.
- hotline text.
- website_url text.
- facebook_url text.
- bank_name text.
- bank_account_name text.
- bank_account_number text.
- transfer_note_template text.
- timezone text not null default 'Asia/Ho_Chi_Minh'.
- status text not null default active.
- created_at timestamptz.
- updated_at timestamptz.

Notes:

- `timezone` là **business-day anchor** cho dữ liệu ngày dùng chung của trường (ADR-012, layer 2): `attendance_date`, `report_date`, `billing_period`, và mốc today/this-month của dashboard đều tính theo timezone này, độc lập với người xem.

### 4.2 users

Purpose: tài khoản đăng nhập toàn hệ thống.

Fields:

- id UUID PK.
- full_name text not null.
- username text.
- phone text.
- email text.
- password_hash text.
- avatar_url text.
- timezone text not null default 'Asia/Ho_Chi_Minh'.
- status text not null default active.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Partial unique index trên `username` (WHERE username IS NOT NULL) — ADR-015.
- Partial unique index trên `phone` (WHERE phone IS NOT NULL) — ADR-015. Mỗi identifier ⇒ đúng một user.

Notes:

- Login identifier là `username` hoặc `phone` + `password` cho mọi role, cả Web lẫn Mobile (ADR-014). Không dùng OTP trong MVP; có thể bổ sung sau.
- `email` là tùy chọn, không phải identifier chính ở MVP.
- `timezone` dùng để **hiển thị timestamp** theo giờ người dùng (ADR-012, layer 1); không dùng để tính ngày nghiệp vụ dùng chung — cái đó neo theo `schools.timezone`.
- Đặt mật khẩu lần đầu / reset qua **invite link + token** (ADR-014).
- Phone của phụ huynh có thể trùng nhau ở bảng `guardians` (cha/mẹ chung số); ràng buộc unique chỉ áp ở tầng `users` (login), không áp ở `guardians`.

### 4.3 school_users

Purpose: user thuộc school với role cụ thể. Đây là **nguồn chân lý về membership + role** (ADR-013); tenant middleware resolve acting role từ bảng này (ADR-011).

Fields:

- id UUID PK.
- school_id UUID FK schools.
- user_id UUID FK users.
- role text not null.
- status text not null default active.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Unique `(school_id, user_id, role)`.
- Role values: owner, admin, teacher, parent.

### 4.4 teachers

Purpose: hồ sơ giáo viên trong một school.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- user_id UUID FK users nullable.
- full_name text not null.
- phone text.
- email text.
- status text not null default active.
- hire_date date.
- note text.
- created_at timestamptz.
- updated_at timestamptz.

### 4.5 classes

Purpose: lớp học.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- name text not null.
- age_group text.
- capacity int.
- status text not null default active.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Unique `(school_id, name)` for active classes if practical.

### 4.6 class_teachers

Purpose: gán giáo viên vào lớp.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- class_id UUID FK classes.
- teacher_id UUID FK teachers.
- role text not null.
- created_at timestamptz.

Constraints:

- Unique `(school_id, class_id, teacher_id, role)`.
- Role values: homeroom, assistant.

### 4.7 students

Purpose: hồ sơ học sinh.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- class_id UUID FK classes nullable.
- student_code text.
- full_name text not null.
- date_of_birth date.
- gender text.
- status text not null default active.
- allergies text.
- vaccination_notes text.
- pickup_notes text.
- general_notes text.
- enrolled_at date.
- withdrawn_at date.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Unique `(school_id, student_code)` when `student_code` not null.

### 4.8 guardians

Purpose: người giám hộ/phụ huynh.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- user_id UUID FK users nullable.
- full_name text not null.
- phone text not null.
- email text.
- status text not null default active.
- created_at timestamptz.
- updated_at timestamptz.

Notes:

- `user_id` nullable: hồ sơ guardian tồn tại được trước khi phụ huynh được mời vào app (ADR-013).
- `phone` **được phép trùng** giữa các hồ sơ (cha/mẹ chung số). Convert lead dedupe theo `(school_id, phone)` — không đặt unique cứng trên cột này (ADR-015).

### 4.9 student_guardians

Purpose: quan hệ student và guardian.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- student_id UUID FK students.
- guardian_id UUID FK guardians.
- relationship text not null.
- is_primary_contact boolean default false.
- can_pickup boolean default false.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Unique `(school_id, student_id, guardian_id)`.

## 5. Admissions Tables

### 5.1 leads

Fields:

- id UUID PK.
- school_id UUID FK schools.
- assigned_user_id UUID FK users nullable.
- child_name text.
- parent_name text.
- phone text not null.
- source text not null.
- status text not null default new.
- appointment_at timestamptz.
- note text.
- converted_student_id UUID FK students nullable.
- created_at timestamptz.
- updated_at timestamptz.

Indexes:

- `(school_id, status)`.
- `(school_id, appointment_at)`.
- `(school_id, phone)`.

### 5.2 lead_activities

Fields:

- id UUID PK.
- school_id UUID FK schools.
- lead_id UUID FK leads.
- actor_user_id UUID FK users nullable.
- activity_type text not null.
- content text.
- next_follow_up_at timestamptz.
- created_at timestamptz.

## 6. Attendance And Daily Report Tables

### 6.1 attendance_records

Fields:

- id UUID PK.
- school_id UUID FK schools.
- class_id UUID FK classes.
- student_id UUID FK students.
- attendance_date date not null.
- status text not null.
- note text.
- recorded_by_user_id UUID FK users.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Unique `(school_id, student_id, attendance_date)`.

Indexes:

- `(school_id, attendance_date)`.
- `(school_id, class_id, attendance_date)`.

### 6.2 daily_reports

Fields:

- id UUID PK.
- school_id UUID FK schools.
- student_id UUID FK students.
- class_id UUID FK classes.
- report_date date not null.
- meal_status text.
- meal_note text.
- nap_status text.
- nap_note text.
- health_status text.
- health_note text.
- teacher_comment text.
- ai_draft text.
- status text not null default draft.
- sent_at timestamptz.
- created_by_user_id UUID FK users.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Unique `(school_id, student_id, report_date)`.

### 6.3 media_assets

Fields:

- id UUID PK.
- school_id UUID FK schools.
- uploaded_by_user_id UUID FK users.
- storage_key text not null.
- public_url text.
- mime_type text.
- size_bytes bigint.
- created_at timestamptz.

### 6.4 daily_report_photos

Fields:

- id UUID PK.
- school_id UUID FK schools.
- daily_report_id UUID FK daily_reports.
- media_asset_id UUID FK media_assets.
- student_id UUID FK students nullable.
- created_at timestamptz.

## 7. Tuition Tables

### 7.1 invoices

Fields:

- id UUID PK.
- school_id UUID FK schools.
- student_id UUID FK students.
- invoice_number text.
- billing_period text.
- due_date date not null.
- subtotal_amount numeric(12,2) not null default 0.
- discount_amount numeric(12,2) not null default 0.
- total_amount numeric(12,2) not null default 0.
- paid_amount numeric(12,2) not null default 0.
- status text not null default draft.
- published_at timestamptz.
- created_at timestamptz.
- updated_at timestamptz.

Constraints:

- Unique `(school_id, invoice_number)`.

### 7.2 invoice_items

Fields:

- id UUID PK.
- school_id UUID FK schools.
- invoice_id UUID FK invoices.
- item_type text not null.
- description text not null.
- quantity numeric(10,2) not null default 1.
- unit_price numeric(12,2) not null.
- amount numeric(12,2) not null.
- created_at timestamptz.

### 7.3 payments

Fields:

- id UUID PK.
- school_id UUID FK schools.
- invoice_id UUID FK invoices.
- amount numeric(12,2) not null.
- paid_at timestamptz not null.
- method text not null.
- reference text.
- note text.
- recorded_by_user_id UUID FK users.
- created_at timestamptz.

## 8. Communication Tables

### 8.1 announcements

Fields:

- id UUID PK.
- school_id UUID FK schools.
- title text not null.
- body text not null.
- ai_original_prompt text.
- ai_rewritten_body text.
- status text not null default draft.
- sent_at timestamptz.
- created_by_user_id UUID FK users.
- created_at timestamptz.
- updated_at timestamptz.

### 8.2 announcement_audiences

Fields:

- id UUID PK.
- school_id UUID FK schools.
- announcement_id UUID FK announcements.
- audience_type text not null.
- class_id UUID FK classes nullable.
- student_id UUID FK students nullable.
- created_at timestamptz.

Audience rules:

- whole_school: no class_id or student_id.
- class: class_id required.
- student: student_id required.

### 8.3 timeline_items

Purpose: parent-facing feed.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- student_id UUID FK students.
- item_type text not null.
- source_id UUID not null.
- title text.
- body text.
- occurred_at timestamptz not null.
- created_at timestamptz.

Item types:

- daily_report.
- announcement.
- invoice.
- photo.
- health.

## 9. Leave Request Tables

### 9.1 leave_requests

Fields:

- id UUID PK.
- school_id UUID FK schools.
- student_id UUID FK students.
- guardian_id UUID FK guardians.
- start_date date not null.
- end_date date not null.
- reason text.
- status text not null default submitted.
- reviewed_by_user_id UUID FK users nullable.
- reviewed_at timestamptz.
- created_at timestamptz.
- updated_at timestamptz.

## 10. AI Tables

### 10.1 ai_requests

Purpose: audit và phân tích usage AI.

Fields:

- id UUID PK.
- school_id UUID FK schools.
- user_id UUID FK users.
- feature text not null.
- input_summary text.
- output_text text.
- model text.
- status text not null.
- error_message text.
- created_at timestamptz.

Features:

- daily_report.
- announcement.
- parent_message_summary.
- ai_chat.

## 11. Audit Tables

### 11.1 audit_logs

Fields:

- id UUID PK.
- school_id UUID FK schools.
- actor_user_id UUID FK users nullable.
- entity_type text not null.
- entity_id UUID not null.
- action text not null.
- old_values jsonb.
- new_values jsonb.
- created_at timestamptz.

Use for:

- Student changes.
- Attendance edits by admin.
- Invoice and payment changes.
- Role changes.

## 12. Index Strategy

Required indexes:

- Every table with `school_id` should index `school_id`.
- High-volume queries need composite indexes with `school_id`.
- Dashboard queries need indexes on date/status.

Examples:

- `attendance_records (school_id, attendance_date)`.
- `leads (school_id, status)`.
- `leads (school_id, appointment_at)`.
- `invoices (school_id, status, due_date)`.
- `timeline_items (school_id, student_id, occurred_at desc)`.

## 13. Data Retention

MVP retention:

- Do not hard delete students, invoices, payments, attendance, reports.
- Use status or soft delete when necessary.
- Media can be deleted only if no longer referenced or by explicit admin action.

## 14. Pending Schema (to design)

Các bảng sau chưa thiết kế, cần bổ sung ở migration/PRD tiếp theo (đồng bộ với code đã scaffold):

- **Notification event model** (review gap B6). Backend đã có port `infrastructure/notification`, nhưng chưa có bảng lưu event/status để retry/debug (08-system-design.md §10 yêu cầu "data model phải sẵn sàng"). Events tối thiểu: announcement_sent, daily_report_sent, invoice_reminder, leave_request_submitted.
- **Soft-delete policy chi tiết**: liệt kê bảng nào dùng `deleted_at` vs dùng cột `status`, và partial unique index kèm `WHERE deleted_at IS NULL` (review gap R13).

## 15. Migration Status

- `0001_init`: `schools`, `users`, `school_users` (đã có timezone/username/unique theo ADR-012/014/015). Đây là các bảng nền cho identity + tenant.
- Các bảng nghiệp vụ còn lại (students, guardians, classes, attendance, daily_reports, invoices, payments, leads, announcements, timeline_items, leave_requests, ai_requests, audit_logs, notification) sẽ thêm ở các migration kế tiếp theo đúng thứ tự phụ thuộc FK.

