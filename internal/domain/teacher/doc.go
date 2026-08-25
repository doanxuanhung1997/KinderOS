// Package teacher owns teacher profiles within a school (06-database.md §4.4).
// A teacher profile can exist without a user account (user_id nullable) until
// invited; login capability requires users + school_users(role=teacher)
// (ADR-013).
package teacher
