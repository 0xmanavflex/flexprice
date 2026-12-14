package banktransaction

import (
	"time"

	"github.com/flexprice/flexprice/internal/types"
)

// Builder changes a copy of a BankTransaction; the original is never mutated.
type Builder struct {
	b BankTransaction
}

// NewBuilder starts a builder from a copy of b.
func NewBuilder(b *BankTransaction) *Builder {
	return &Builder{b: *b}
}

// WithCustomerID sets the customer a person chose; nil clears the choice.
func (bb *Builder) WithCustomerID(customerID *string) *Builder {
	bb.b.CustomerID = customerID
	return bb
}

// WithSplit sets the split a person saved; nil clears it.
func (bb *Builder) WithSplit(split *types.BankTransactionSplit) *Builder {
	bb.b.Split = split
	return bb
}

// WithAutoApply records whether auto-apply confirmed the line and why it could not, on a copy of the evidence.
func (bb *Builder) WithAutoApply(applied bool, failure string) *Builder {
	evidence := *bb.b.Evidence()
	evidence.AutoApplied, evidence.AutoApplyError = applied, failure
	bb.b.MatchEvidence = &evidence
	return bb
}

// WithUpdatedAt sets when the line last changed.
func (bb *Builder) WithUpdatedAt(at time.Time) *Builder {
	bb.b.UpdatedAt = at
	return bb
}

// Build returns the resulting bank transaction copy.
func (bb *Builder) Build() *BankTransaction {
	out := bb.b
	return &out
}
