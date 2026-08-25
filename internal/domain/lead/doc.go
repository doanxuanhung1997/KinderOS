// Package lead owns the admissions CRM: leads and lead_activities
// (06-database.md §5). Status workflow per 05-workflows.md §2. Convert-to-student
// creates student + guardian in one transaction, dedupes guardian by
// (school_id, phone), and is idempotent via leads.converted_student_id (ADR-013).
package lead
