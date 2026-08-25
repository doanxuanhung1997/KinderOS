// Package attendance owns daily attendance records (06-database.md §6.1).
// Invariant: one record per (school_id, student_id, attendance_date). The
// business date is anchored to schools.timezone (ADR-012). Submit is an upsert;
// admin edits are audit-logged.
package attendance
