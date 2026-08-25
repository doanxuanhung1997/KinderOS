// Package payment owns payment records against invoices (06-database.md §7.3).
// Recording a payment recalculates the invoice paid_amount and status within a
// single transaction (database.TransactionManager) to avoid races, and writes
// an audit log.
package payment
