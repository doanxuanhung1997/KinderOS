# KinderOS API Design

## 1. API Principles

KinderOS Backend cung cấp REST API cho Website Admin và Mobile App.

Principles:

- RESTful, predictable, versioned.
- JSON request/response.
- Auth required by default.
- Every request operates inside a school context.
- Role-based authorization per endpoint.
- Avoid business logic in frontend.

API groups (ADR-009 — một deployable, chia route theo client):

```text
/web-api/v1      Website Admin  (owner, admin)
/mobile-api/v1   Mobile app     (teacher, parent)
/identity-api/v1 Shared auth    (login/refresh/logout/me — dùng chung cho cả 2 client)
```

Không có `admin-api` trong MVP (ADR-010: provisioning school/owner bằng script/CLI nội bộ, chưa có subscription/billing). Web và Mobile dùng chung Service layer nhưng có DTO riêng.

## 2. Authentication

### 2.1 Login

```http
POST /identity-api/v1/login
```

Request:

```json
{
  "identifier": "0900000000",
  "password": "secret"
}
```

Response:

```json
{
  "access_token": "...",
  "refresh_token": "...",
  "user": {
    "id": "uuid",
    "full_name": "Nguyen Van A",
    "roles": [
      {
        "school_id": "uuid",
        "school_name": "Mam Non Hoa Sen",
        "role": "owner"
      }
    ]
  }
}
```

### 2.2 Refresh

Đổi refresh token lấy cặp token mới. Access token là stateless (ADR-009).

```http
POST /identity-api/v1/refresh
```

Request:

```json
{ "refresh_token": "..." }
```

Response:

```json
{ "access_token": "...", "refresh_token": "..." }
```

- 401 nếu refresh token không hợp lệ / hết hạn / không phải loại `refresh`.

### 2.3 Logout

```http
POST /identity-api/v1/logout
```

Access token là stateless nên logout là client-side discard; server trả `204`.
Thu hồi refresh token sẽ bổ sung khi có token store.

### 2.4 Current User

Trả identity của user đang đăng nhập (dùng chung shape `user` với login).
Cần access token, KHÔNG cần tenant context (`X-School-Id`).

```http
GET /identity-api/v1/me
Authorization: Bearer <access_token>
```

Response: giống object `user` trong Login (§2.1).

- 401 nếu thiếu / sai access token (refresh token bị từ chối tại đây).

### 2.5 Select School Context And Acting Role

Frontend sends the tenant selector, and — on Mobile, where a user may hold
several roles in one school — the acting role (ADR-011):

```http
X-School-Id: uuid
X-Acting-Role: teacher   # optional; mobile sends teacher|parent
```

Tenant resolution (không tin client body):

1. Auth middleware verify JWT signature tại chỗ → `user_id` (ADR-009).
2. Tenant middleware đọc `X-School-Id`, verify membership qua `school_users`.
3. Acting role: Web mặc định owner/admin; Mobile lấy từ `X-Acting-Role` (phải là role user thực sự có); nếu không gửi, chọn role ưu tiên cao nhất user có trong group đó.
4. Mỗi API group giới hạn acting role: `/web-api` chỉ owner/admin; `/mobile-api` chỉ teacher/parent.

Request context mang `(school_id, user_id, acting_role)`; Authorization Matrix (§15) enforce theo `acting_role`. Resource-scope (teacher → lớp được gán, parent → con liên kết) do service layer kiểm tra thêm.

## 3. Error Format

All errors use a consistent shape:

```json
{
  "error": {
    "code": "validation_error",
    "message": "Invalid request.",
    "details": [
      {
        "field": "phone",
        "message": "Phone is required."
      }
    ]
  }
}
```

Common status codes:

- 400 validation error.
- 401 unauthenticated.
- 403 forbidden.
- 404 not found.
- 409 conflict.
- 500 internal error.

## 4. Pagination And Filtering

List endpoints support:

```text
?page=1&page_size=20&search=abc
```

List response:

```json
{
  "data": [],
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 100
  }
}
```

## 5. School APIs

### 5.1 Get Current School

```http
GET /web-api/v1/school
```

Roles: owner, admin.

### 5.2 Update School

```http
PATCH /web-api/v1/school
```

Roles: owner, admin.

Request:

```json
{
  "name": "Mam Non Hoa Sen",
  "hotline": "0900000000",
  "address": "Ho Chi Minh City",
  "bank_name": "VCB",
  "bank_account_name": "CONG TY ABC",
  "bank_account_number": "123456789"
}
```

## 6. Dashboard APIs

### 6.1 Admin Dashboard

```http
GET /web-api/v1/dashboard/overview?date=2026-07-25
```

Roles: owner, admin.

Response:

```json
{
  "total_students": 120,
  "present_today": 105,
  "absent_today": 10,
  "late_today": 5,
  "new_leads": 8,
  "upcoming_tours": 3,
  "unpaid_tuition_amount": 45000000,
  "monthly_revenue": 180000000
}
```

## 7. Admissions APIs

### 7.1 List Leads

```http
GET /web-api/v1/leads?status=new&source=facebook&page=1&page_size=20
```

Roles: owner, admin.

### 7.2 Create Lead

```http
POST /web-api/v1/leads
```

Request:

```json
{
  "child_name": "Be An",
  "parent_name": "Chi Lan",
  "phone": "0900000000",
  "source": "facebook",
  "note": "Quan tam lop 3 tuoi"
}
```

### 7.3 Update Lead

```http
PATCH /web-api/v1/leads/{lead_id}
```

### 7.4 Add Lead Activity

```http
POST /web-api/v1/leads/{lead_id}/activities
```

Request:

```json
{
  "activity_type": "call",
  "content": "Da goi, phu huynh hen tham quan thu 7",
  "next_follow_up_at": "2026-07-27T02:00:00Z"
}
```

### 7.5 Convert Lead To Student

```http
POST /web-api/v1/leads/{lead_id}/convert
```

Request:

```json
{
  "student": {
    "full_name": "Nguyen Bao An",
    "date_of_birth": "2022-05-10",
    "gender": "female",
    "class_id": "uuid"
  },
  "guardian": {
    "full_name": "Nguyen Thi Lan",
    "phone": "0900000000",
    "relationship": "mother"
  }
}
```

## 8. Student APIs

### 8.1 List Students

```http
GET /web-api/v1/students?class_id=uuid&status=active&search=an
```

Roles: owner, admin, teacher with class scope.

### 8.2 Create Student

```http
POST /web-api/v1/students
```

Roles: owner, admin.

### 8.3 Get Student

```http
GET /web-api/v1/students/{student_id}
```

Roles:

- Owner/Admin: any student in school.
- Teacher: students in assigned class.
- Parent: linked children only.

### 8.4 Update Student

```http
PATCH /web-api/v1/students/{student_id}
```

Roles: owner, admin.

### 8.5 Add Guardian To Student

```http
POST /web-api/v1/students/{student_id}/guardians
```

Roles: owner, admin.

## 9. Class APIs

```http
GET /web-api/v1/classes
POST /web-api/v1/classes
GET /web-api/v1/classes/{class_id}
PATCH /web-api/v1/classes/{class_id}
POST /web-api/v1/classes/{class_id}/teachers
POST /web-api/v1/classes/{class_id}/students
```

Roles:

- Owner/Admin: full management.
- Teacher: read assigned classes only.

## 10. Teacher Mobile APIs

### 10.1 Today

```http
GET /mobile-api/v1/teacher/today?date=2026-07-25
```

Response:

```json
{
  "date": "2026-07-25",
  "classes": [
    {
      "id": "uuid",
      "name": "Lop Mam",
      "student_count": 24,
      "attendance_completed": false,
      "daily_reports_completed": 10
    }
  ]
}
```

### 10.2 Class Roster

```http
GET /mobile-api/v1/teacher/classes/{class_id}/students
```

### 10.3 Submit Attendance

```http
POST /mobile-api/v1/teacher/classes/{class_id}/attendance
```

Request:

```json
{
  "date": "2026-07-25",
  "records": [
    {
      "student_id": "uuid",
      "status": "present",
      "note": ""
    }
  ]
}
```

## 11. Daily Report APIs

### 11.1 Upsert Daily Report

```http
PUT /mobile-api/v1/daily-reports/{student_id}/{date}
```

Roles: teacher assigned to class, owner, admin.

### 11.2 Generate AI Comment

```http
POST /mobile-api/v1/daily-reports/{daily_report_id}/ai-comment
```

Response:

```json
{
  "draft": "Hom nay con an tot, ngu ngoan va tham gia cac hoat dong vui ve..."
}
```

### 11.3 Send Daily Report

```http
POST /mobile-api/v1/daily-reports/{daily_report_id}/send
```

Controls:

- Report must be reviewed by teacher.
- Sending creates parent timeline item.

## 12. Parent Mobile APIs

### 12.1 My Children

```http
GET /mobile-api/v1/parent/children
```

### 12.2 Timeline

```http
GET /mobile-api/v1/parent/children/{student_id}/timeline?page=1&page_size=20
```

### 12.3 Tuition

```http
GET /mobile-api/v1/parent/children/{student_id}/invoices
```

### 12.4 Leave Request

```http
POST /mobile-api/v1/parent/children/{student_id}/leave-requests
```

Request:

```json
{
  "start_date": "2026-07-28",
  "end_date": "2026-07-28",
  "reason": "Be bi sot"
}
```

## 13. Tuition APIs

```http
GET /web-api/v1/invoices
POST /web-api/v1/invoices
GET /web-api/v1/invoices/{invoice_id}
PATCH /web-api/v1/invoices/{invoice_id}
POST /web-api/v1/invoices/{invoice_id}/publish
POST /web-api/v1/invoices/{invoice_id}/payments
POST /web-api/v1/invoices/{invoice_id}/remind
```

Roles:

- Owner/Admin: manage.
- Parent: read linked child invoices through parent mobile endpoints.

## 14. Announcement APIs

```http
GET /web-api/v1/announcements
POST /web-api/v1/announcements
GET /web-api/v1/announcements/{announcement_id}
PATCH /web-api/v1/announcements/{announcement_id}
POST /web-api/v1/announcements/{announcement_id}/ai-rewrite
POST /web-api/v1/announcements/{announcement_id}/send
```

Send request:

```json
{
  "audiences": [
    {
      "type": "class",
      "class_id": "uuid"
    }
  ]
}
```

## 15. Authorization Matrix

| Area | Owner | Admin | Teacher | Parent |
| --- | --- | --- | --- | --- |
| Dashboard | Full | Full | No | No |
| School Settings | Full | Edit limited | No | No |
| Leads | Full | Full | No | No |
| Students | Full | Full | Assigned class read | Own child read |
| Classes | Full | Full | Assigned read | No |
| Attendance | Full | Full | Assigned write | Own child read |
| Daily Report | Full | Full | Assigned write | Own child read |
| Tuition | Full | Full | No | Own child read |
| Announcement | Full | Full | No | Read targeted |
| Leave Request | View | View | View assigned | Create own child |

## 16. API Versioning

MVP dùng `v1` cho cả ba prefix: `/web-api/v1`, `/mobile-api/v1`, `/identity-api/v1`.

Breaking changes require `v2` (ví dụ `/web-api/v2`). Non-breaking additions can stay in v1.

