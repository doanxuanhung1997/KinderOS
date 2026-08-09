# KinderOS Product Requirements Document

## 1. Product Summary

KinderOS là SaaS quản lý vận hành cho trường mầm non tư thục nhỏ tại Việt Nam. Sản phẩm gồm Website Admin, Mobile App và Backend SaaS multi-tenant.

Mục tiêu Phase 1 là giúp trường thay thế các công cụ rời rạc như Excel, sổ giấy, Facebook, Zalo và Google Drive bằng một nền tảng đơn giản, tập trung vào vận hành hằng ngày.

## 2. Personas

### 2.1 School Owner

Chủ trường thường là người ra quyết định mua sản phẩm. Họ cần nắm tuyển sinh, học sinh, học phí, giáo viên và tình hình phụ huynh trong ngày.

Nhu cầu chính:

- Xem tình hình trường trong 1 đến 3 phút.
- Biết lead nào cần gọi.
- Biết học phí nào chưa thu.
- Biết lớp nào đang thiếu điểm danh hoặc báo cáo.
- Gửi thông báo chuyên nghiệp cho phụ huynh.

### 2.2 Office Admin

Nhân sự văn phòng hỗ trợ nhập liệu và theo dõi vận hành.

Nhu cầu chính:

- Nhập lead.
- Cập nhật học sinh.
- Xếp lớp.
- Tạo invoice.
- Ghi nhận thanh toán.
- Chuẩn bị thông báo.

### 2.3 Teacher

Giáo viên cần hoàn thành công việc lớp trong ngày, không cần chức năng quản trị.

Nhu cầu chính:

- Xem lớp mình phụ trách.
- Điểm danh nhanh.
- Ghi nhận ăn, ngủ, sức khỏe.
- Upload ảnh.
- Tạo nhận xét ngày nhanh.
- Gửi báo cáo cho phụ huynh.

### 2.4 Parent

Phụ huynh muốn biết con hôm nay thế nào, nhận thông báo và theo dõi học phí.

Nhu cầu chính:

- Xem timeline của con.
- Xem ảnh.
- Nhận thông báo.
- Xem học phí.
- Xin nghỉ.
- Chat hoặc phản hồi với trường.

## 3. Product Scope

### 3.1 Website Admin

Website Admin dành cho chủ trường và văn phòng.

Phase 1 modules:

- Dashboard.
- School settings.
- Auth and users.
- Admissions CRM.
- Students.
- Classes.
- Teachers.
- Parents.
- Attendance report.
- Tuition.
- Communication announcements.
- AI Daily Report review.

### 3.2 Mobile App

Mobile App là một app duy nhất. Sau khi login, user vào Teacher Mode hoặc Parent Mode theo role. Nếu user có nhiều role, app cho chọn role.

Teacher Mode:

- Today.
- Attendance.
- Meal.
- Nap.
- Health.
- Photos.
- Comments.
- Complete daily report.

Parent Mode:

- Timeline.
- Photos.
- Announcements.
- Tuition.
- Leave request.
- Chat.
- Child profile.

### 3.3 Backend SaaS

Backend cung cấp REST API, multi-tenant, dùng PostgreSQL, Redis, background worker, storage và notification service.

## 4. MVP Requirements

### 4.1 School Management

Trường có thể cấu hình:

- Tên trường.
- Logo.
- Địa chỉ.
- Hotline.
- Website.
- Facebook.
- Thông tin chuyển khoản.
- Năm học và trạng thái hoạt động.

Acceptance criteria:

- Mỗi user chỉ xem được school mà họ thuộc về.
- Mọi dữ liệu nghiệp vụ được ghi với `school_id`.
- Admin có thể cập nhật thông tin trường.

### 4.2 Auth And Role

Hệ thống hỗ trợ các role:

- Owner.
- Admin.
- Teacher.
- Parent.

Acceptance criteria:

- User đăng nhập bằng số điện thoại hoặc email.
- User có thể thuộc nhiều school trong tương lai, nhưng MVP có thể giới hạn một school nếu cần.
- Mobile app phân mode theo role.
- API kiểm tra role và school context ở mọi endpoint.

### 4.3 Admissions CRM

Lead tuyển sinh đi qua workflow:

Facebook hoặc nguồn khác -> Lead -> Gọi -> Đặt lịch tham quan -> Đến trường -> Đăng ký -> Đóng học phí -> Student.

Lead fields:

- Tên phụ huynh hoặc trẻ.
- Số điện thoại.
- Nguồn.
- Ngày hẹn.
- Trạng thái.
- Ghi chú.
- Người phụ trách.

Acceptance criteria:

- Admin tạo, sửa, lọc lead.
- Admin cập nhật trạng thái lead.
- Admin chuyển lead thành student.
- Dashboard hiển thị lead mới và lịch tham quan.

### 4.4 Student Management

Student fields:

- Họ tên.
- Ngày sinh.
- Giới tính.
- Lớp.
- Cha.
- Mẹ.
- Người đón.
- Dị ứng.
- Tiêm chủng.
- Ghi chú.
- Trạng thái học.

Acceptance criteria:

- Admin thêm, sửa, tìm kiếm học sinh.
- Student gắn với class.
- Student có nhiều guardian.
- Student có thể chuyển lớp.
- Student có trạng thái active, paused, graduated, withdrawn.

### 4.5 Class And Teacher

Class fields:

- Tên lớp.
- Độ tuổi.
- Giáo viên chủ nhiệm.
- Giáo viên phụ.
- Sức chứa.
- Trạng thái.

Acceptance criteria:

- Admin tạo lớp.
- Admin gán teacher vào lớp.
- Teacher chỉ thấy lớp được gán.
- Attendance dùng danh sách học sinh theo lớp.

### 4.6 Attendance

Teacher tick đơn giản:

- Present.
- Absent.
- Late.

Acceptance criteria:

- Teacher điểm danh theo ngày và lớp.
- Mỗi student có một attendance record mỗi ngày.
- Admin xem báo cáo điểm danh toàn trường.
- Dashboard hiển thị đi học hôm nay và nghỉ hôm nay.

### 4.7 Daily Report

Teacher ghi nhận:

- Ăn.
- Ngủ.
- Sức khỏe.
- Ảnh.
- Nhận xét.

AI có thể hỗ trợ viết nhận xét đẹp từ các tick đơn giản.

Acceptance criteria:

- Teacher có thể tick trạng thái nhanh.
- Teacher xem bản nháp AI trước khi gửi.
- AI không tự gửi nếu giáo viên chưa xác nhận.
- Parent xem báo cáo trên timeline.

### 4.8 Tuition

Tuition MVP quản lý invoice và thanh toán thủ công, chưa cần online payment.

Fee items:

- Học phí.
- Ăn.
- Xe.
- Ngoại khóa.
- Khác.

Acceptance criteria:

- Admin tạo invoice cho một hoặc nhiều student.
- Invoice có due date.
- Admin ghi nhận thanh toán.
- Invoice có trạng thái unpaid, partially_paid, paid, overdue, cancelled.
- Parent xem học phí và thông tin chuyển khoản.
- Hệ thống có reminder cơ bản.

### 4.9 Communication

MVP tập trung thông báo một chiều từ trường tới phụ huynh.

Acceptance criteria:

- Admin tạo announcement.
- Admin chọn gửi toàn trường, theo lớp hoặc theo student.
- AI hỗ trợ viết lại thông báo lịch sự.
- Parent xem thông báo trong app.
- Notification có thể triển khai sau, nhưng data model phải sẵn sàng.

## 5. Constraints

- Sản phẩm phải đơn giản cho người không rành công nghệ.
- Không được biến MVP thành ERP.
- Backend phải multi-tenant ngay từ đầu.
- Database phải thiết kế để mở rộng nhưng không over-engineer.
- API phải rõ ràng, dễ dùng cho Next.js và Flutter.

## 6. Definition Of Done For Phase 1

Phase 1 được xem là hoàn thành khi:

- Một trường có thể được onboard end-to-end.
- Admin quản lý lead, học sinh, lớp, giáo viên, học phí.
- Teacher điểm danh và gửi daily report.
- Parent xem timeline, thông báo, học phí.
- Dashboard phản ánh số liệu vận hành cơ bản.
- Dữ liệu tenant được cô lập theo `school_id`.

