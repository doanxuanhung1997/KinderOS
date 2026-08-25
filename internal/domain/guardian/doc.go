// Package guardian owns guardian/parent profiles and the student_guardians link
// (06-database.md §4.8-4.9). Guardian phone MAY repeat across profiles; dedupe
// on convert by (school_id, phone) (ADR-013/ADR-015). A guardian profile can
// exist without a user account (user_id nullable) until invited to the app.
package guardian
