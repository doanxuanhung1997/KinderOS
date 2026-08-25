// Package student owns student profiles (06-database.md §4.7). It follows the
// same layering as package school: model + Repository interface + Service, with
// the SQL implementation in repository/postgres. All queries scoped by
// school_id (ADR-004). Status lifecycle: active, paused, graduated, withdrawn.
package student
