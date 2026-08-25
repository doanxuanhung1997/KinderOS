// Package ai abstracts the LLM provider behind a port so business services stay
// provider-agnostic (08-system-design.md §9). Guardrails (ADR-006): draft only,
// no autonomous send, no business-data changes. Every call is audited in
// ai_requests. Note review risk: child/health data sent to a third party needs
// a privacy decision before enabling in production.
package ai

import "context"

// Drafter produces assistive text drafts (daily-report comment, announcement
// rewrite). The caller always reviews before sending.
type Drafter interface {
	// Draft returns generated text for a feature given a structured prompt.
	Draft(ctx context.Context, feature, prompt string) (text string, err error)
}
