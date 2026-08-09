# KinderOS Vision

## 1. One-line Vision

KinderOS là "Operating System for Kindergarten": một nền tảng SaaS giúp các trường mầm non tư thục nhỏ tại Việt Nam quản lý tuyển sinh, học sinh, lớp học, giáo viên, phụ huynh, học phí, điểm danh, giao tiếp và AI từ một nơi duy nhất.

## 2. Product Positioning

KinderOS không được định vị là "phần mềm quản lý trường học" chung chung.

KinderOS được định vị là:

> Nền tảng giúp chủ trường mầm non tư quản lý toàn bộ hoạt động hằng ngày của trường từ một nơi, thay cho Excel, sổ giấy, Zalo, Facebook và Google Drive rời rạc.

Khách hàng mua KinderOS không chỉ mua phần mềm. Họ mua sự gọn gàng trong vận hành, khả năng nắm tình hình trường mỗi ngày và một quy trình chuyên nghiệp hơn với phụ huynh.

## 3. Target Customer

KinderOS phục vụ nhóm khách hàng hẹp nhưng rõ:

- Trường mầm non tư thục tại Việt Nam.
- Quy mô 30 đến 200 học sinh.
- 5 đến 20 giáo viên.
- Chủ trường thường kiêm quản lý vận hành.
- Đang dùng Excel, sổ giấy, Facebook, Zalo, Google Drive.
- Có nhu cầu chuyên nghiệp hóa vận hành nhưng chưa đủ phức tạp để cần ERP.

KinderOS không ưu tiên:

- Chuỗi trường lớn.
- Trường quốc tế.
- Trường công lập.
- Các tổ chức cần ERP, payroll, kế toán đầy đủ hoặc hệ thống camera/GPS phức tạp.

## 4. Core Promise

Khi chủ trường mở Website Admin, họ phải trả lời được ngay:

- Hôm nay có bao nhiêu học sinh đi học.
- Hôm nay có bao nhiêu học sinh nghỉ.
- Có bao nhiêu lead mới.
- Có bao nhiêu lịch tham quan sắp tới.
- Bao nhiêu học phí chưa thu.
- Doanh thu tháng này là bao nhiêu.
- Có vấn đề giao tiếp nào với phụ huynh cần xử lý không.

Khi giáo viên mở Mobile App, họ chỉ cần thấy công việc hôm nay:

- Điểm danh.
- Ăn.
- Ngủ.
- Sức khỏe.
- Ảnh.
- Nhận xét.
- Hoàn thành báo cáo ngày.

Khi phụ huynh mở Mobile App, họ chỉ cần thấy thông tin về con:

- Timeline.
- Ảnh.
- Thông báo.
- Học phí.
- Xin nghỉ.
- Chat.
- Thông tin con.

## 5. Product Principles

### 5.1 Simplicity First

Mọi trải nghiệm phải đơn giản hơn Excel, sổ giấy và Zalo. Nếu một workflow khiến chủ trường hoặc giáo viên phải suy nghĩ quá nhiều, workflow đó chưa đạt.

### 5.2 Vertical SaaS, Not Generic CRM

KinderOS chỉ phục vụ trường mầm non. Không xây CRM chung, không mở rộng sớm sang trung tâm ngoại ngữ, trường phổ thông hoặc ngành khác.

### 5.3 Owner-first Operations

Chủ trường là người trả tiền và là người chịu áp lực vận hành. Dashboard, báo cáo, học phí, lead và lớp học phải giúp chủ trường nắm trường nhanh.

### 5.4 Teacher Workflow Must Be Linear

Giáo viên không dùng app để quản trị. App giáo viên là checklist công việc hằng ngày, càng ít menu càng tốt.

### 5.5 Parent Experience Must Feel Trustworthy

Phụ huynh cần cảm giác trường minh bạch, chuyên nghiệp và quan tâm tới con. Timeline, ảnh, thông báo và học phí phải rõ ràng.

### 5.6 AI Is Assistive

AI chỉ viết, tóm tắt, trả lời và gợi ý. AI không tự quyết định học phí, chính sách, thanh toán, điểm danh hoặc dữ liệu nghiệp vụ quan trọng.

### 5.7 Every Record Belongs To A School

KinderOS là SaaS multi-tenant. Mọi dữ liệu nghiệp vụ phải thuộc về một `school_id`. Đây là nguyên tắc kiến trúc xuyên suốt.

## 6. MVP Definition

MVP thành công khi có thể triển khai thực tế cho 5 trường đầu tiên với các năng lực:

- Tạo và quản lý trường.
- Đăng nhập, phân quyền cơ bản.
- Quản lý lead tuyển sinh.
- Chuyển lead thành học sinh.
- Quản lý học sinh, lớp, giáo viên, phụ huynh.
- Giáo viên điểm danh đơn giản.
- Theo dõi học phí và thanh toán thủ công.
- Phụ huynh xem timeline, thông báo, học phí.
- AI hỗ trợ viết báo cáo ngày cho giáo viên.

## 7. Non-goals

Không làm trong MVP:

- ERP.
- Payroll.
- Kế toán đầy đủ.
- Quản lý kho.
- Camera AI.
- Face recognition.
- GPS xe đưa đón.
- Online payment phức tạp.
- White-label.
- Marketplace.
- Subscription billing cho chính KinderOS.

## 8. Strategic Roadmap

Phase 1 tập trung vào nền tảng vận hành lõi để triển khai 5 trường đầu tiên.

Phase 2 mở rộng giao tiếp, website trường, notification, online payment và AI Chat để phục vụ 20 đến 30 trường.

Phase 3 mở rộng lên quy mô 100+ trường với white-label, API, marketplace, billing, subscription và các tính năng AI/automation nâng cao.

## 9. Success Metrics

### Product Adoption

- Số trường active hằng tuần.
- Số giáo viên dùng app hằng ngày.
- Tỷ lệ học sinh được điểm danh mỗi ngày.
- Tỷ lệ phụ huynh mở timeline/thông báo.

### Business Health

- Số trường trả tiền.
- Monthly recurring revenue.
- Churn theo trường.
- Thời gian onboarding một trường mới.

### Operational Value

- Số lead được tạo và follow-up.
- Tỷ lệ lead chuyển thành học sinh.
- Tỷ lệ invoice được thanh toán đúng hạn.
- Số báo cáo ngày được gửi cho phụ huynh.

### AI Value

- Số báo cáo ngày được AI hỗ trợ viết.
- Số thông báo được AI hỗ trợ viết.
- Tỷ lệ nội dung AI được người dùng chỉnh sửa trước khi gửi.

