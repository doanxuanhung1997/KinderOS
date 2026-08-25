// Package notification abstracts push/email/SMS delivery (08-system-design.md
// §10). Phase 1 may deliver in-app only; the event model must exist regardless
// (review gap B6 — notification tables still to be designed in 06-database.md).
package notification

import "context"

// Sender is the delivery port. FCM is the initial push provider.
type Sender interface {
	// Send delivers a notification event to a user's registered devices/channels.
	Send(ctx context.Context, userID, title, body string) error
}
