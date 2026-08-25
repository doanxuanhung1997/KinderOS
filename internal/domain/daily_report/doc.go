// Package dailyreport owns daily reports and their photos (06-database.md §6.2,
// §6.4). Invariant: one report per (school_id, student_id, report_date), report
// date anchored to schools.timezone (ADR-012). AI produces a draft only; the
// teacher reviews and sends. Sending publishes a parent timeline item.
package dailyreport
