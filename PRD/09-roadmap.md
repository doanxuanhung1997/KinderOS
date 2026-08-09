# KinderOS Roadmap

## 1. Roadmap Philosophy

KinderOS roadmap phải phục vụ mục tiêu đưa sản phẩm vào trường thật càng sớm càng tốt, nhưng không phá vỡ nền tảng kiến trúc multi-tenant.

Ưu tiên:

1. Product Design.
2. Database Design.
3. API Design.
4. System Design.
5. UI Wireframe.
6. Backend Go.
7. Flutter.

Không code trước khi tài liệu sản phẩm, dữ liệu, API và system đủ rõ.

## 2. Phase 0: Product And Architecture Documents

Goal: hoàn thiện tài liệu để đội product/design/dev có cùng cách hiểu.

Deliverables:

- Vision.
- PRD.
- User journeys.
- Feature specification.
- Workflows.
- Database design.
- API design.
- System design.
- Roadmap.
- UI wireframes sau bộ tài liệu nền.

Exit criteria:

- Scope MVP rõ.
- Non-goals rõ.
- Data model đủ cho Phase 1.
- API surface đủ cho Web và Mobile.
- Có thể chia backlog dev.

## 3. Phase 1: MVP For First 5 Schools

Goal: triển khai được cho 5 trường mầm non tư nhỏ đầu tiên.

### 3.1 Product Scope

Admin Web:

- Login.
- Dashboard.
- School settings.
- Admissions CRM.
- Students.
- Classes.
- Teachers.
- Parents/Guardians.
- Attendance report.
- Tuition.
- Announcements.

Teacher Mobile:

- Login.
- Role selection.
- Today.
- Attendance.
- Meal.
- Nap.
- Health.
- Photos.
- AI daily comment draft.
- Send daily report.

Parent Mobile:

- Login.
- Child selection.
- Timeline.
- Daily report.
- Announcements.
- Tuition.
- Leave request.

Backend:

- Auth.
- RBAC.
- Multi-tenant school context.
- REST API.
- PostgreSQL schema.
- File upload.
- AI Daily Report.
- AI Announcement rewrite.

### 3.2 Implementation Milestones

Milestone 1: Foundation

- Repo structure.
- Backend service skeleton.
- Web app skeleton.
- Mobile app skeleton.
- Database migrations.
- Auth and school context.

Milestone 2: Admin Core

- School settings.
- Users and roles.
- Classes.
- Teachers.
- Students.
- Guardians.

Milestone 3: Admissions

- Leads.
- Lead activities.
- Lead status workflow.
- Convert lead to student.
- Dashboard lead metrics.

Milestone 4: Attendance And Reports

- Teacher class roster.
- Attendance submit.
- Admin attendance report.
- Daily report draft.
- AI daily comment.
- Parent timeline.

Milestone 5: Tuition

- Invoice creation.
- Invoice items.
- Publish invoice.
- Record payment.
- Parent invoice view.
- Reminder data flow.

Milestone 6: Communication

- Announcements.
- AI rewrite.
- Audience targeting.
- Parent announcement view.

Milestone 7: Pilot Readiness

- Seed/demo data.
- Basic onboarding checklist.
- Bug fixing.
- Tenant isolation tests.
- Deployment to staging.
- First school onboarding.

### 3.3 Phase 1 Success Criteria

- 5 schools onboarded.
- 80%+ school days have attendance recorded.
- 60%+ active parents open app weekly.
- 70%+ daily reports sent through KinderOS in pilot classes.
- Tuition unpaid list used by owner/admin weekly.
- No confirmed tenant data leakage.

## 4. Phase 2: Growth To 20-30 Schools

Goal: tăng giá trị giao tiếp, tuyển sinh và automation.

Features:

- Website trường.
- Chat.
- AI Chat for website/Facebook.
- Knowledge Base.
- Workflow automation.
- Push notification.
- Online payment.
- Advanced dashboard.
- Import Excel for onboarding.
- Basic analytics.

Key improvements:

- Reduce onboarding time.
- Increase parent engagement.
- Support more lead sources.
- Improve tuition collection.

Success criteria:

- 20 to 30 paying schools.
- Onboarding under 3 days per school.
- AI Chat resolves common questions with human review/handoff.
- Online payment adoption measurable.

## 5. Phase 3: Scale To 100+ Schools

Goal: xây nền tảng quy mô lớn hơn và tăng doanh thu trên mỗi trường.

Features:

- White Label.
- Subscription billing.
- API.
- Marketplace.
- Advanced AI.
- Voice AI.
- Camera AI.
- Advanced reporting.
- Multi-branch support if needed.

Architecture upgrades:

- Stronger queue infrastructure.
- Advanced observability.
- Data warehouse or analytics store.
- More granular permissions.
- Rate limiting by school.
- Advanced audit and compliance.

Success criteria:

- 100+ schools.
- Stable infra at higher media and notification volume.
- Clear expansion revenue path.

## 6. Backlog Prioritization Rules

Prioritize a feature if:

- It helps owner see school status faster.
- It reduces teacher daily workload.
- It improves parent trust.
- It helps collect tuition.
- It improves lead conversion.
- It strengthens tenant isolation or security.

Deprioritize a feature if:

- It belongs to ERP/payroll/accounting.
- It is impressive but not used weekly.
- It complicates teacher workflow.
- It requires heavy integration before product-market validation.
- It makes AI decide business actions.

## 7. Key Risks

### 7.1 Onboarding Complexity

Schools may have messy Excel files and inconsistent data.

Mitigation:

- Start with manual onboarding checklist.
- Add import template after observing real data.

### 7.2 Teacher Adoption

Teachers may see app as extra work.

Mitigation:

- Keep teacher flow linear.
- Make daily report faster than writing manually.
- Avoid admin menus in Teacher Mode.

### 7.3 Parent App Adoption

Parents may ignore app if information is not useful.

Mitigation:

- Timeline and photos must be valuable.
- Tuition and announcements must be clear.
- Push notification in Phase 2.

### 7.4 Scope Creep

Requests for payroll, accounting, inventory and camera can distract MVP.

Mitigation:

- Maintain non-goals.
- Use roadmap phase gating.
- Solve mầm non operations first.

### 7.5 Tenant Data Leakage

Multi-tenant mistakes are critical.

Mitigation:

- `school_id` on all business tables.
- Middleware school context.
- Repository tests.
- Audit logs.

## 8. Next Documentation Step

Sau bộ tài liệu này, bước tiếp theo nên là:

1. UI information architecture.
2. Admin Web wireframes.
3. Teacher Mobile wireframes.
4. Parent Mobile wireframes.
5. Detailed backlog with epics and user stories.

