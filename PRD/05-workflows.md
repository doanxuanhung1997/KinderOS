# KinderOS Workflows

## 1. Workflow Design Rules

Workflow trong KinderOS phải ngắn, tuyến tính và đúng bối cảnh trường mầm non nhỏ.

Rules:

- Admin workflow có thể có bảng, filter, form.
- Teacher workflow phải ưu tiên checklist và thao tác một chạm.
- Parent workflow phải ưu tiên đọc, xác nhận và gửi yêu cầu đơn giản.
- AI luôn tạo draft, người dùng quyết định gửi hoặc lưu.

## 2. Admissions Workflow

### 2.1 Lead Intake

Sources:

- Facebook.
- Website.
- Zalo.
- Referral.
- Walk-in.
- Other.

Steps:

1. Admin tạo lead.
2. Nhập tên, số điện thoại, nguồn, ghi chú.
3. Gán người phụ trách nếu có.
4. Status mặc định là New.

### 2.2 Follow-up

Steps:

1. Admin mở danh sách lead New hoặc Contacted.
2. Gọi phụ huynh.
3. Ghi chú kết quả.
4. Chọn status tiếp theo.
5. Nếu có lịch tham quan, nhập appointment date.

Allowed transitions:

- New -> Contacted.
- Contacted -> Tour Scheduled.
- Tour Scheduled -> Visited.
- Visited -> Registered.
- Registered -> Paid.
- Paid -> Converted.
- Any active status -> Lost.

### 2.3 Convert Lead To Student

Steps:

1. Admin mở lead.
2. Chọn Convert to Student.
3. Hệ thống prefill thông tin đã có.
4. Admin bổ sung ngày sinh, giới tính, guardian, lớp.
5. Hệ thống tạo student, guardian relationship và optional initial invoice.
6. Lead chuyển status Converted.

Controls:

- Không convert lead thiếu tên học sinh hoặc guardian phone.
- Không convert hai lần cùng lead.

## 3. Attendance Workflow

### 3.1 Teacher Attendance

Steps:

1. Teacher mở Today.
2. Chọn lớp.
3. Hệ thống hiển thị danh sách student active.
4. Teacher tick Present, Absent hoặc Late.
5. Teacher lưu điểm danh.

Defaults:

- Có thể default tất cả Present để tick nhanh, nhưng cần UX rõ ràng.
- Leave request approved hoặc submitted có thể gợi ý Absent.

Controls:

- Một student chỉ có một attendance record cho mỗi ngày.
- Teacher chỉ điểm danh lớp được gán.
- Admin có thể chỉnh sửa với audit log.

### 3.2 Admin Attendance Report

Steps:

1. Admin mở Attendance Report.
2. Chọn ngày.
3. Xem tổng present, absent, late theo lớp.
4. Bấm vào lớp để xem danh sách.
5. Export CSV ở phase sau nếu cần.

## 4. Daily Report Workflow

### 4.1 Teacher Inputs

Teacher ghi nhận:

- Meal: ate well, ate some, did not eat, note.
- Nap: slept well, slept some, did not sleep, note.
- Health: normal, needs attention, note.
- Photos: upload and tag students.
- Comment ticks: happy, active, calm, social, needs support.

### 4.2 AI Draft

Steps:

1. Teacher hoàn thành tick.
2. Teacher bấm Generate comment.
3. Backend gửi dữ liệu có cấu trúc tới AI.
4. AI trả về draft bằng tiếng Việt lịch sự, tự nhiên.
5. Teacher chỉnh sửa.
6. Teacher gửi report.

Controls:

- AI không được tự gửi.
- Draft phải dựa trên dữ liệu teacher nhập.
- Nếu health có cảnh báo, AI không được làm nhẹ vấn đề quá mức.

### 4.3 Parent Timeline Publish

Steps:

1. Daily report được gửi.
2. Timeline item được tạo cho parent.
3. Parent mở app và xem report.

## 5. Tuition Workflow

### 5.1 Invoice Creation

Steps:

1. Admin vào Tuition.
2. Chọn billing period.
3. Chọn student hoặc class.
4. Thêm line items: học phí, ăn, xe, ngoại khóa, khác.
5. Kiểm tra tổng tiền.
6. Lưu invoice draft hoặc publish.

Controls:

- Invoice phải có student, due date và ít nhất một line item.
- Published invoice hiển thị cho parent.

### 5.2 Payment Recording

Steps:

1. Admin nhận chuyển khoản hoặc tiền mặt.
2. Mở invoice.
3. Chọn Record payment.
4. Nhập amount, paid date, method, reference.
5. Hệ thống cập nhật paid amount và status.

Status rules:

- paid amount = 0: Unpaid.
- paid amount > 0 and < total: Partially Paid.
- paid amount >= total: Paid.
- due date qua hạn and unpaid/partially paid: Overdue.
- Admin có thể Cancel invoice nếu tạo sai.

### 5.3 Reminder

Steps:

1. Admin lọc unpaid hoặc overdue.
2. Chọn gửi reminder.
3. Hệ thống tạo message từ template.
4. Parent nhận thông báo trong app.

## 6. Announcement Workflow

### 6.1 Create Announcement

Steps:

1. Admin nhập nội dung thô.
2. Optional: dùng AI rewrite.
3. Chọn audience.
4. Preview.
5. Send.

Controls:

- Announcement có draft và sent state.
- Không gửi nếu không có audience.
- AI rewrite không thay đổi ý nghĩa chính sách.

## 7. Leave Request Workflow

Steps:

1. Parent chọn con.
2. Chọn ngày hoặc khoảng ngày nghỉ.
3. Nhập lý do.
4. Gửi request.
5. Teacher/Admin xem trong Today hoặc Attendance.
6. Attendance gợi ý Absent.

Controls:

- Leave request không tự sửa attendance đã chốt nếu không có rule rõ.
- Teacher/Admin vẫn có quyền xác nhận điểm danh cuối cùng.

## 8. Onboarding Workflow For A New School

Steps:

1. KinderOS tạo school tenant.
2. Tạo owner account.
3. Owner cập nhật thông tin trường.
4. Import hoặc nhập lớp.
5. Import hoặc nhập teacher.
6. Import hoặc nhập student và parent.
7. Tạo invoice mẫu.
8. Teacher thử điểm danh.
9. Parent thử xem timeline.
10. Go-live.

MVP có thể nhập liệu thủ công trước. Import Excel là P1 nếu onboarding thực tế quá chậm.

