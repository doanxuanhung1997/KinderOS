# KinderOS Feature Specification

## 1. Feature Prioritization

Các tính năng được chia theo mức:

- P0: Bắt buộc cho Phase 1 MVP.
- P1: Nên có trong Phase 1 nếu không làm chậm launch.
- P2: Để Phase 2 hoặc sau.

## 2. P0 Features

### 2.1 School Profile

Admin quản lý thông tin trường.

Core fields:

- School name.
- Logo.
- Address.
- Hotline.
- Website.
- Facebook.
- Bank account name.
- Bank name.
- Bank account number.
- Transfer note template.

Key behavior:

- Thông tin chuyển khoản hiển thị trong invoice cho phụ huynh.
- Logo và tên trường hiển thị trên Admin và Parent App.

### 2.2 Authentication And Role

User đăng nhập và được phân quyền.

Roles:

- Owner.
- Admin.
- Teacher.
- Parent.

Key behavior:

- Owner/Admin dùng Website Admin.
- Teacher/Parent dùng Mobile App.
- User có nhiều role sẽ chọn role sau login.

### 2.3 Dashboard

Dashboard là màn hình đầu tiên của Owner/Admin.

Cards:

- Tổng học sinh active.
- Đi học hôm nay.
- Nghỉ hôm nay.
- Lead mới.
- Lịch tham quan sắp tới.
- Học phí chưa thu.
- Doanh thu tháng.
- Thông báo hoặc phản hồi cần xử lý.

Key behavior:

- Mỗi card click được để xem danh sách chi tiết.
- Số liệu giới hạn trong school hiện tại.

### 2.4 Admissions CRM

Quản lý lead tuyển sinh theo workflow ngành mầm non.

Lead status:

- New.
- Contacted.
- Tour Scheduled.
- Visited.
- Registered.
- Paid.
- Converted.
- Lost.

Lead source:

- Facebook.
- Website.
- Referral.
- Walk-in.
- Zalo.
- Other.

Key behavior:

- Tạo lead nhanh.
- Ghi chú lịch sử chăm sóc.
- Đặt ngày hẹn.
- Chuyển lead thành student.

### 2.5 Students

Quản lý hồ sơ học sinh.

Core fields:

- Full name.
- Date of birth.
- Gender.
- Student code.
- Class.
- Status.
- Allergies.
- Vaccination notes.
- Pickup people.
- General notes.

Key behavior:

- Search theo tên và mã học sinh.
- Gắn parent/guardian.
- Gắn lớp.
- Xem lịch sử điểm danh và học phí.

### 2.6 Parents And Guardians

Quản lý người liên hệ của học sinh.

Core fields:

- Full name.
- Phone.
- Email.
- Relationship.
- Is primary contact.
- Can pickup.

Key behavior:

- Một student có nhiều guardian.
- Một guardian có thể liên kết nhiều student.
- Parent account có thể được mời dùng app.

### 2.7 Classes

Quản lý lớp học.

Core fields:

- Class name.
- Age group.
- Capacity.
- Homeroom teacher.
- Assistant teachers.
- Status.

Key behavior:

- Gán students vào class.
- Gán teachers vào class.
- Teacher chỉ thấy lớp được gán.

### 2.8 Attendance

Điểm danh hằng ngày.

Statuses:

- Present.
- Absent.
- Late.

Key behavior:

- Teacher tick theo lớp và ngày.
- Parent leave request có thể gợi ý trạng thái absent.
- Admin xem report theo ngày.

### 2.9 Daily Report

Teacher tạo báo cáo ngày cho từng student.

Sections:

- Attendance.
- Meal.
- Nap.
- Health.
- Photos.
- Comment.

Key behavior:

- Teacher tick nhanh.
- AI tạo nội dung nhận xét từ dữ liệu tick.
- Teacher duyệt trước khi gửi.
- Parent xem report trên timeline.

### 2.10 Tuition

Quản lý invoice và payment thủ công.

Invoice fields:

- Student.
- Billing period.
- Line items.
- Subtotal.
- Discount.
- Total.
- Paid amount.
- Due date.
- Status.

Payment fields:

- Amount.
- Paid date.
- Method.
- Reference.
- Note.

Key behavior:

- Tạo invoice.
- Gửi reminder.
- Ghi nhận payment.
- Parent xem invoice.

### 2.11 Announcements

Thông báo một chiều từ trường tới phụ huynh.

Audience:

- Whole school.
- Class.
- Student.

Key behavior:

- Admin tạo draft.
- AI hỗ trợ rewrite.
- Admin gửi sau khi duyệt.
- Parent xem trong app.

## 3. P1 Features

### 3.1 Leave Request

Parent gửi yêu cầu xin nghỉ.

Key behavior:

- Parent chọn student, ngày, lý do.
- Teacher/Admin xem trước khi điểm danh.
- Leave request liên kết với attendance.

### 3.2 Photo Album

Teacher upload ảnh theo lớp hoặc student.

Key behavior:

- Ảnh có thể gắn với daily report.
- Parent chỉ xem ảnh của con hoặc album lớp nếu được phép.

### 3.3 Basic Notifications

Thông báo push/email/SMS có thể chưa đầy đủ ở MVP, nhưng hệ thống cần model notification event.

Events:

- Announcement sent.
- Daily report sent.
- Invoice reminder.
- Leave request submitted.

### 3.4 Basic Analytics

Báo cáo đơn giản:

- Lead conversion.
- Attendance trend.
- Tuition collection.

## 4. P2 Features

- AI Chat cho website/Facebook/Zalo.
- Website trường.
- Online payment.
- Workflow automation.
- Advanced notification.
- Parent chat.
- White-label.
- Subscription billing.
- Camera AI.
- Voice AI.
- Public API.
- Marketplace.

## 5. Feature Boundaries

Không biến Tuition thành kế toán tổng hợp.

Không biến Teachers thành payroll.

Không biến Admissions thành CRM chung cho mọi ngành.

Không biến Communication thành social network.

Không để AI tự thay đổi dữ liệu nghiệp vụ quan trọng.

