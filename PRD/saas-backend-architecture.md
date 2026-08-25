# Preschool SaaS Backend Architecture

> **Reconciliation note (ADR-009 / ADR-010).** Tài liệu này là bản thiết kế gốc. Một số điểm đã được điều chỉnh khi chốt ADR; khi mâu thuẫn, **ADR trong `10-decisions.md` và code trong repo là nguồn chân lý**:
>
> - **Một deployable duy nhất** `preschool-api` (Modular Monolith). `identity-api` **không** deploy riêng ở MVP — Identity là **module nội bộ** (`internal/domain/identity`), verify JWT signature tại chỗ (ADR-009).
> - **Không có `admin-api`** trong MVP. Provisioning school/owner đầu tiên bằng **script/CLI nội bộ** (ADR-010).
> - **Không có domain/bảng `subscription` và `billing`** trong MVP (ADR-010). Các phần `subscription_controller`, `billing_controller`, `admin_api/`, domain `subscription/` bên dưới là **định hướng Phase 2/3**, chưa thuộc scope hiện tại.
> - Route group thực tế: `/web-api/v1`, `/mobile-api/v1`, và auth dùng chung `/api/v1/auth`.
> - Bổ sung timezone 2 lớp (`users.timezone`, `schools.timezone` — ADR-012) và auth username/phone + password (ADR-014/015).

## 1. Mục tiêu

Architecture được thiết kế cho SaaS quản lý trường mầm non, tập trung nhóm trường quy mô nhỏ (<100 trẻ/cơ sở).

Các nguyên tắc chính:

- HTTP framework: **Gin**
- 3 API groups:
  - `web-api`: quản lý nhà trường
  - `mobile-api`: giáo viên, phụ huynh, quản lý nhà trường
  - `admin-api`: nhân viên quản trị của công ty SaaS
- Tất cả user dùng chung `identity-api`
- Business logic được dùng chung giữa Web/Mobile/Admin
- Service không biết bất kỳ chi tiết nào liên quan đến database
- Service chỉ phụ thuộc vào **Repository Interface**
- Repository Implementation chịu trách nhiệm toàn bộ DB access
- PostgreSQL + `pgx` + `sqlc`
- Context được truyền xuyên suốt request
- Multi-tenant theo `school_id`
- Ưu tiên Modular Monolith, chưa microservice hóa business
- Constructor Injection, không dùng DI framework ở MVP

---

# 2. Architecture tổng thể

```text
                         CLIENTS
                            │
             ┌──────────────┼──────────────┐
             │              │              │
             ▼              ▼              ▼
          WEB APP       MOBILE APP      ADMIN APP
             │              │              │
             ▼              ▼              ▼
        web-api         mobile-api       admin-api
             │              │              │
             └──────────────┼──────────────┘
                            │
                         CONTROLLER
                            │
                            ▼
                         SERVICE
                            │
                  Repository Interface
                            │
                            ▼
                  Repository Implementation
                            │
                     ┌──────┴──────┐
                     │             │
                   sqlc           Redis
                     │
                     ▼
                 PostgreSQL
```

Identity được tách riêng:

```text
CLIENT
  │
  ▼
identity-api
  │
Identity Service
  │
Identity Repository
  │
PostgreSQL
```

---

# 3. Service Boundary

> **ADR-009 override:** MVP chỉ có **một deployment** `preschool-api`. Identity là module nội bộ, không deploy riêng. Sơ đồ 2-service dưới đây là định hướng để có thể tách `identity-api` ở Phase 2+ khi cần — code boundary giữ sẵn cho việc tách sau.

Định hướng service (Phase 2+):

```text
preschool-platform/
├── identity-api/     (Phase 2+ — MVP: module nội bộ trong preschool-api)
└── preschool-api/
```

`preschool-api` là **Modular Monolith** và chứa:

```text
web-api
mobile-api
admin-api
```

Không nên tách ngay thành:

```text
student-service
teacher-service
attendance-service
tuition-service
...
```

Lý do:

- SaaS đang ở giai đoạn MVP
- Một người/nhóm nhỏ vận hành
- Giảm deployment complexity
- Giảm network call
- Dễ debug
- Dễ transaction
- Dễ refactor domain
- Vẫn có thể tách service sau này nếu boundary rõ

Nguyên tắc:

> **Code boundary trước, deployment boundary sau.**

---

# 4. Project Structure

```text
preschool-platform/
│
├── identity-api/
│   │
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   │
│   ├── internal/
│   │   │
│   │   ├── controller/
│   │   │   ├── auth_controller.go
│   │   │   ├── user_controller.go
│   │   │   └── session_controller.go
│   │   │
│   │   ├── service/
│   │   │   ├── auth_service.go
│   │   │   ├── user_service.go
│   │   │   └── session_service.go
│   │   │
│   │   ├── repository/
│   │   │   ├── user_repository.go
│   │   │   ├── session_repository.go
│   │   │   └── postgres/
│   │   │       ├── user_repository.go
│   │   │       └── session_repository.go
│   │   │
│   │   ├── model/
│   │   ├── middleware/
│   │   └── infrastructure/
│   │
│   ├── migrations/
│   ├── sql/
│   └── go.mod
│
│
├── preschool-api/
│   │
│   ├── cmd/
│   │   └── api/
│   │       └── main.go
│   │
│   ├── internal/
│   │   │
│   │   ├── controller/
│   │   │   │
│   │   │   ├── web_api/
│   │   │   │   ├── router.go
│   │   │   │   ├── school_controller.go
│   │   │   │   ├── student_controller.go
│   │   │   │   ├── parent_controller.go
│   │   │   │   ├── teacher_controller.go
│   │   │   │   ├── class_controller.go
│   │   │   │   ├── attendance_controller.go
│   │   │   │   ├── tuition_controller.go
│   │   │   │   └── report_controller.go
│   │   │   │
│   │   │   ├── mobile_api/
│   │   │   │   ├── router.go
│   │   │   │   ├── auth_controller.go
│   │   │   │   ├── me_controller.go
│   │   │   │   ├── student_controller.go
│   │   │   │   ├── attendance_controller.go
│   │   │   │   ├── daily_report_controller.go
│   │   │   │   ├── tuition_controller.go
│   │   │   │   └── notification_controller.go
│   │   │   │
│   │   │   └── admin_api/
│   │   │       ├── router.go
│   │   │       ├── school_controller.go
│   │   │       ├── user_controller.go
│   │   │       ├── subscription_controller.go
│   │   │       ├── billing_controller.go
│   │   │       └── dashboard_controller.go
│   │   │
│   │   ├── domain/
│   │   │   ├── school/
│   │   │   │   ├── model.go
│   │   │   │   ├── service.go
│   │   │   │   └── repository.go
│   │   │   │
│   │   │   ├── student/
│   │   │   │   ├── model.go
│   │   │   │   ├── service.go
│   │   │   │   └── repository.go
│   │   │   │
│   │   │   ├── parent/
│   │   │   ├── teacher/
│   │   │   ├── class/
│   │   │   ├── attendance/
│   │   │   ├── daily_report/
│   │   │   ├── tuition/
│   │   │   ├── payment/
│   │   │   ├── enrollment/
│   │   │   └── subscription/
│   │   │
│   │   ├── repository/
│   │   │   └── postgres/
│   │   │       ├── school.go
│   │   │       ├── student.go
│   │   │       ├── parent.go
│   │   │       ├── teacher.go
│   │   │       ├── class.go
│   │   │       ├── attendance.go
│   │   │       └── ...
│   │   │
│   │   ├── middleware/
│   │   │   ├── auth.go
│   │   │   ├── tenant.go
│   │   │   ├── permission.go
│   │   │   ├── request_id.go
│   │   │   ├── recovery.go
│   │   │   └── logging.go
│   │   │
│   │   ├── infrastructure/
│   │   │   ├── database/
│   │   │   │   ├── postgres.go
│   │   │   │   └── sqlc/
│   │   │   ├── redis/
│   │   │   ├── storage/
│   │   │   ├── notification/
│   │   │   └── payment/
│   │   │
│   │   └── config/
│   │       └── config.go
│   │
│   ├── migrations/
│   ├── sql/
│   │   ├── queries/
│   │   └── schema/
│   │
│   ├── tests/
│   ├── Dockerfile
│   ├── sqlc.yaml
│   └── go.mod
│
├── docs/
├── scripts/
├── docker-compose.yml
├── Makefile
└── README.md
```

---

# 5. Resource Organization

Nguyên tắc tổ chức:

> **Controller phân theo Client/API, Domain phân theo Business Resource.**

Ví dụ:

```text
controller/
├── web_api/
├── mobile_api/
└── admin_api/
```

Trong khi business:

```text
domain/
├── school/
├── student/
├── parent/
├── teacher/
├── class/
├── attendance/
├── daily_report/
├── tuition/
├── payment/
├── enrollment/
└── subscription/
```

Điều này cho phép 3 API dùng chung business logic nhưng vẫn có request/response khác nhau.

---

# 6. Dependency Rule

Dependency direction:

```text
Controller
    │
    ▼
Domain Service
    │
    ▼
Repository Interface
    ▲
    │
Repository Implementation
    │
    ▼
Infrastructure / Database
```

Chi tiết:

```text
web-api Controller ─────┐
mobile-api Controller ──┼──> Domain Service
admin-api Controller ───┘
                              │
                              ▼
                     Repository Interface
                              ▲
                              │
                     PostgreSQL Repository
                              │
                              ▼
                           sqlc/pgx
                              │
                              ▼
                         PostgreSQL
```

---

# 7. Controller Layer

Controller chỉ chịu trách nhiệm HTTP.

Controller được phép:

- Parse request
- Parse path parameter
- Parse query parameter
- Validate request DTO
- Lấy `context.Context`
- Gọi Service
- Mapping error → HTTP status
- Mapping domain result → response DTO
- Trả JSON

Controller không được:

- Viết SQL
- Gọi `pgx`
- Gọi `sqlc`
- Biết DB schema
- Chứa business logic
- Tự transaction
- Truy cập Repository trực tiếp

Ví dụ:

```go
func (c *StudentController) Get(ctx *gin.Context) {
    schoolID := tenant.FromContext(ctx)
    studentID := ctx.Param("id")

    student, err := c.service.GetByID(
        ctx.Request.Context(),
        schoolID,
        studentID,
    )

    if err != nil {
        // map service error -> HTTP response
        return
    }

    ctx.JSON(http.StatusOK, student)
}
```

---

# 8. Service Layer

Service là nơi chứa **Business Logic**.

Service:

- Không biết PostgreSQL
- Không biết SQL
- Không biết pgx
- Không biết sqlc
- Không biết Redis implementation
- Không phụ thuộc concrete Repository
- Chỉ phụ thuộc Repository Interface

Ví dụ:

```go
type Service struct {
    repo Repository
}

func NewService(repo Repository) *Service {
    return &Service{
        repo: repo,
    }
}

func (s *Service) GetByID(
    ctx context.Context,
    schoolID string,
    studentID string,
) (*Student, error) {
    return s.repo.GetByID(
        ctx,
        schoolID,
        studentID,
    )
}
```

Service có thể chứa:

```text
Validation
Business Rules
Permission decisions
Workflow
Domain calculations
Calling multiple repositories
Calling external domain adapters
```

Nhưng không chứa DB implementation.

---

# 9. Repository Interface

Repository interface là contract giữa Service và Persistence layer.

Ví dụ:

```go
type Repository interface {
    GetByID(
        ctx context.Context,
        schoolID string,
        studentID string,
    ) (*Student, error)

    Create(
        ctx context.Context,
        student *Student,
    ) error

    Update(
        ctx context.Context,
        student *Student,
    ) error

    Delete(
        ctx context.Context,
        schoolID string,
        studentID string,
    ) error
}
```

Mỗi resource có interface riêng:

```text
StudentRepository
ParentRepository
TeacherRepository
ClassRepository
AttendanceRepository
TuitionRepository
PaymentRepository
SubscriptionRepository
```

Không tạo một generic repository khổng lồ:

```go
// Không dùng
type Repository interface {
    GetStudent()
    GetTeacher()
    GetParent()
    GetClass()
    ...
}
```

---

# 10. Repository Implementation

Repository implementation là nơi duy nhất xử lý database.

```text
repository/postgres/
├── student.go
├── teacher.go
├── parent.go
├── class.go
└── ...
```

Ví dụ:

```go
type StudentRepository struct {
    queries *db.Queries
}

func NewStudentRepository(
    queries *db.Queries,
) *StudentRepository {
    return &StudentRepository{
        queries: queries,
    }
}
```

Implementation:

```go
func (r *StudentRepository) GetByID(
    ctx context.Context,
    schoolID string,
    studentID string,
) (*student.Student, error) {

    row, err := r.queries.GetStudentByID(
        ctx,
        db.GetStudentByIDParams{
            SchoolID:  schoolID,
            StudentID: studentID,
        },
    )

    if err != nil {
        return nil, err
    }

    return mapStudent(row), nil
}
```

Service hoàn toàn không cần biết implementation này tồn tại.

---

# 11. Database Stack

Recommended:

```text
PostgreSQL
    │
    ▼
   pgx
    │
    ▼
  sqlc
    │
    ▼
Repository Implementation
```

Không cần ORM.

SQL:

```text
sql/
├── schema/
│   ├── schools.sql
│   ├── students.sql
│   ├── classes.sql
│   └── ...
│
└── queries/
    ├── schools.sql
    ├── students.sql
    ├── classes.sql
    └── ...
```

Repository consume generated code từ `sqlc`.

---

# 12. Context Propagation

Context phải đi xuyên suốt:

```text
Client
  │
  ▼
Gin
  │
  ▼
Controller
  │
  │ ctx.Request.Context()
  ▼
Service
  │
  ▼
Repository Interface
  │
  ▼
Postgres Repository
  │
  ▼
sqlc
  │
  ▼
PostgreSQL
```

Không tạo context mới tùy tiện:

```go
// Không nên
context.Background()
context.TODO()
```

trong request flow.

Mục tiêu:

- Request cancellation
- Timeout
- Trace
- Request ID
- Tenant context
- Authentication context

---

# 13. Multi-Tenant Architecture

SaaS có nhiều trường.

`school_id` là security boundary.

Repository query phải filter tenant:

```sql
SELECT *
FROM students
WHERE school_id = $1
  AND id = $2;
```

Không dùng:

```sql
SELECT *
FROM students
WHERE id = $1;
```

đối với resource thuộc trường.

Flow:

```text
JWT
 │
 ▼
user_id
 │
 ▼
Auth Middleware
 │
 ▼
Tenant Middleware
 │
 ▼
school_id
 │
 ▼
Gin Context
 │
 ▼
Controller
 │
 ▼
Service
 │
 ▼
Repository
```

Không tin `school_id` gửi từ client.

Không nên cho client quyết định tenant bằng body:

```json
{
  "school_id": "school-123"
}
```

Tenant phải được resolve từ authenticated identity/membership.

---

# 14. Authentication

Tất cả client dùng chung:

```text
identity-api
```

Identity chịu trách nhiệm:

```text
Authentication
├── Login
├── Logout
├── Refresh Token
├── Password
├── OTP
└── Session

Identity
├── User
├── Account
└── Identity Provider

Authorization foundation
├── Role
├── Permission
└── Role assignment
```

Business relationship thuộc `preschool-api`:

```text
User
  │
  ├── School A → Teacher
  ├── School B → Parent
  └── Company → Admin
```

Identity không nên chứa toàn bộ preschool business logic.

---

# 15. JWT

Sau login:

```http
POST /identity-api/v1/auth/login
```

Identity trả:

```json
{
  "access_token": "...",
  "refresh_token": "...",
  "expires_in": 3600
}
```

Access token nên chứa thông tin tối thiểu:

```json
{
  "sub": "user_123",
  "iss": "identity-api",
  "exp": 1787580000
}
```

Không nhét business data lớn vào JWT.

Ví dụ không nên:

```json
{
  "student_count": 93,
  "school_name": "...",
  "tuition_plan": "..."
}
```

---

# 16. JWT Validation

Không gọi `identity-api` ở mọi request chỉ để validate token.

Không nên:

```text
GET /students
   │
   ├──> identity-api
   │       validate token
   │
   └──> PostgreSQL
```

Thay vào đó:

```text
JWT
 │
 ▼
preschool-api
 │
 ▼
Verify signature locally
 │
 ▼
user_id
 │
 ▼
Business Logic
```

Identity API chủ yếu xử lý:

- Login
- Refresh token
- Logout/revoke
- Password
- OTP
- Identity operations

---

# 17. API Groups

## Web API

Dành cho quản lý nhà trường:

```text
/web-api/v1/

schools
students
parents
teachers
classes
attendance
tuition
reports
settings
```

## Mobile API

Dành cho giáo viên, phụ huynh, quản lý trường:

```text
/mobile-api/v1/

auth
me
students
attendance
daily-reports
notifications
tuition
```

## Admin API (Phase 2+ — KHÔNG thuộc MVP, ADR-010)

> Không có `admin-api` trong MVP. Provisioning school/owner bằng script/CLI nội bộ; subscription/plans/billing hoãn sang Phase 2/3. Phần dưới là định hướng tương lai.

Dành cho công ty SaaS (tương lai):

```text
/admin-api/v1/

schools
users
subscriptions
plans
billing
system
analytics
```

---

# 18. Shared Service

Ba controller group có thể dùng chung một Service:

```text
web_api/student_controller.go
             │
             ├──────────┐
                        ▼
mobile_api/student_controller.go
             │       Student Service
             ├──────────┘
                        │
                        ▼
                Student Repository
```

Admin cũng có thể dùng:

```text
admin_api/student_controller.go
             │
             ▼
       Student Service
```

Không duplicate business logic.

---

# 19. Response DTO

Không nên dùng cùng một HTTP response DTO cho Web/Mobile/Admin.

Ví dụ domain:

```text
Student
```

Web có thể trả:

```json
{
  "id": "...",
  "name": "...",
  "parent": "...",
  "class": "...",
  "tuition": {}
}
```

Mobile có thể trả:

```json
{
  "id": "...",
  "name": "...",
  "avatar": "...",
  "class": "Lá 1"
}
```

Domain model được dùng chung, nhưng HTTP response DTO có thể khác nhau.

Flow:

```text
Domain Model
    │
    ├── Web Response DTO
    ├── Mobile Response DTO
    └── Admin Response DTO
```

---

# 20. Gin Router

Router được chia theo client:

```text
controller/
├── web_api/
│   └── router.go
├── mobile_api/
│   └── router.go
└── admin_api/
    └── router.go
```

Root router:

```go
func NewRouter(...) *gin.Engine {
    r := gin.New()

    r.Use(
        gin.Recovery(),
        RequestID(),
        Logger(),
    )

    webAPI.RegisterRoutes(r)
    mobileAPI.RegisterRoutes(r)
    adminAPI.RegisterRoutes(r)

    return r
}
```

Ví dụ Web:

```go
func RegisterRoutes(r *gin.Engine) {
    api := r.Group("/web-api/v1")

    api.Use(Auth())
    api.Use(Tenant())

    api.GET("/students", studentController.List)
    api.GET("/students/:id", studentController.Get)
}
```

Admin:

```go
api := r.Group("/admin-api/v1")

api.Use(Auth())
api.Use(AdminPermission())

api.GET("/schools", schoolController.List)
api.GET("/subscriptions", subscriptionController.List)
```

---

# 21. Middleware

```text
middleware/
├── request_id.go
├── logging.go
├── recovery.go
├── auth.go
├── tenant.go
└── permission.go
```

Web request:

```text
Request
 ↓
Request ID
 ↓
Recovery
 ↓
Logger
 ↓
Auth
 ↓
Tenant
 ↓
Permission
 ↓
Controller
```

Mobile:

```text
Request
 ↓
Auth
 ↓
Tenant
 ↓
Role / Permission
 ↓
Controller
```

Admin:

```text
Request
 ↓
Auth
 ↓
Admin Permission
 ↓
Controller
```

---

# 22. Dependency Injection

Không cần DI framework ở MVP.

Dùng Constructor Injection.

Ví dụ:

```go
pool := database.NewPostgres(...)

queries := db.New(pool)

studentRepository :=
    postgres.NewStudentRepository(queries)

studentService :=
    student.NewService(studentRepository)

studentController :=
    controller.NewStudentController(studentService)
```

Dependency graph:

```text
PostgresStudentRepository
          │
          │ implements
          ▼
StudentRepository
          ▲
          │
    StudentService
          ▲
          │
StudentController
```

Tất cả wiring tập trung ở `main.go` hoặc composition root.

---

# 23. Transaction

Service không nên trực tiếp dùng:

```go
*sql.Tx
*pgx.Tx
```

vì như vậy Service sẽ biết DB implementation.

Nếu business workflow cần transaction qua nhiều repository, có thể thiết kế abstraction:

```go
type TransactionManager interface {
    WithinTransaction(
        ctx context.Context,
        fn func(ctx context.Context) error,
    ) error
}
```

Service vẫn không biết `pgx.Tx`.

Transaction implementation nằm dưới infrastructure/repository.

---

# 24. Design Patterns

Architecture sử dụng các pattern đơn giản:

```text
Gin
 │
 └── Controller / Transport Pattern

Service
 │
 └── Application Service Pattern

Repository
 │
 └── Repository Pattern

Repository Implementation
 │
 └── Adapter Pattern

Dependency Injection
 │
 └── Constructor Injection

Authentication
 │
 └── Middleware Pattern

External Services
 │
 └── Adapter Pattern

Multiple business algorithms
 │
 └── Strategy Pattern khi thực sự cần

Reliable async events
 │
 └── Outbox Pattern khi cần
```

Không cố sử dụng design pattern nếu không có vấn đề thực tế cần giải quyết.

---

# 25. Những thứ không nên dùng

## Generic Repository

Không:

```go
type Repository[T any] interface {
    Get(...)
    Create(...)
    Update(...)
}
```

Domain business thường khác nhau, generic hóa quá sớm làm mất tính rõ ràng.

## Generic Service

Không:

```go
BaseService[T]
```

Service nên thể hiện business rule cụ thể.

## Repository khổng lồ

Không:

```go
type Repository interface {
    GetStudent()
    GetTeacher()
    GetParent()
    GetClass()
    GetAttendance()
}
```

Mỗi domain có Repository Interface riêng.

## Service truy cập DB trực tiếp

Không:

```go
type StudentService struct {
    db *pgxpool.Pool
}
```

Không:

```go
s.db.Query(...)
```

## Controller truy cập Repository

Không:

```text
Controller → Repository
```

Controller chỉ:

```text
Controller → Service
```

## `utils/` khổng lồ

Tránh:

```text
utils/
helpers/
common/
```

nhét mọi thứ vào đó.

---

# 26. Request Flow hoàn chỉnh

Ví dụ:

```http
GET /web-api/v1/students/123
Authorization: Bearer <JWT>
```

Flow:

```text
                         HTTP Request
                              │
                              ▼
                         Gin Router
                              │
                              ▼
                         Auth Middleware
                              │
                         verify JWT
                              │
                              ▼
                        Tenant Middleware
                              │
                      resolve school_id
                              │
                              ▼
                       Permission Check
                              │
                              ▼
                    Student Controller
                              │
                              │ ctx
                              ▼
                     Student Service
                              │
                              │ ctx
                              ▼
                  StudentRepository Interface
                              │
                              │
                              ▼
              PostgreSQL StudentRepository
                              │
                              ▼
                            sqlc
                              │
                              ▼
                         PostgreSQL
                              │
                              ▼
                        Domain Student
                              │
                              ▼
                     Web Response DTO
                              │
                              ▼
                           JSON
```

---

# 27. Nguyên tắc Architecture

## Rule 1

> Controller không chứa business logic.

## Rule 2

> Service không biết database implementation.

## Rule 3

> Service chỉ phụ thuộc Repository Interface.

## Rule 4

> Repository Implementation là nơi duy nhất xử lý DB.

## Rule 5

> Không để `pgx`, `sqlc`, SQL leak vào Service.

## Rule 6

> Controller không truy cập Repository trực tiếp.

## Rule 7

> Web/Mobile/Admin share Service nhưng có thể có DTO riêng.

## Rule 8

> Tenant isolation phải được enforce ở persistence layer.

## Rule 9

> Context phải được truyền xuyên suốt request.

## Rule 10

> Không microservice hóa business trước khi có lý do thực tế.

---

# 28. Final Architecture

```text
                         ┌─────────────────┐
                         │   identity-api  │
                         └────────┬────────┘
                                  │
                              JWT / Identity
                                  │
                                  ▼
┌─────────────────────────────────────────────────────────┐
│                     preschool-api                       │
│                                                         │
│   ┌──────────┐    ┌────────────┐    ┌────────────┐     │
│   │ web-api  │    │ mobile-api │    │ admin-api  │     │
│   └────┬─────┘    └─────┬──────┘    └──────┬─────┘     │
│        │                 │                  │           │
│        └─────────────────┼──────────────────┘           │
│                          ▼                              │
│                    ┌──────────┐                         │
│                    │ Service  │                         │
│                    └────┬─────┘                         │
│                         │                               │
│                 Repository Interface                   │
│                         │                               │
│                         ▼                               │
│                 ┌──────────────┐                        │
│                 │ Repository   │                        │
│                 │ PostgreSQL   │                        │
│                 │ sqlc / pgx   │                        │
│                 └──────┬───────┘                        │
│                        │                                │
└────────────────────────┼────────────────────────────────┘
                         ▼
                    PostgreSQL
```

## Architecture Decision

| Thành phần | Quyết định |
|---|---|
| HTTP Framework | Gin |
| Architecture | Modular Monolith |
| API | Web / Mobile / Admin |
| Identity | Shared `identity-api` |
| Business Logic | Shared Service |
| DB abstraction | Repository Interface |
| DB implementation | Repository |
| Database | PostgreSQL |
| DB Driver | pgx |
| SQL generation | sqlc |
| ORM | Không dùng |
| DI | Constructor Injection |
| Multi-tenancy | `school_id` |
| Authentication | JWT |
| Middleware | Gin Middleware |
| Async/Event | Chỉ thêm khi cần |
| Microservices | Chưa tách business |
| Transaction | Abstraction, không leak `pgx.Tx` |
