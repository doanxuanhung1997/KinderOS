// Package tuition owns invoices and invoice items (06-database.md §7.1-7.2).
// Manual payment tracking only — not accounting (ADR-007). Invoice status and
// paid_amount recalculation run inside a transaction (see package payment);
// billing_period is anchored to schools.timezone (ADR-012).
package tuition
