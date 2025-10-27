package domain

import "time"

// DDD Entity
type Claim struct {
    ID        string
    Title     string
    Amount    int64
    Status    string // e.g., "PENDING", "APPROVED", "REJECTED"
    CreatedAt time.Time
    UpdatedAt time.Time
}

func (c *Claim) Approve() {
    // TODO: add business rules for approval (authorization, validation, etc.)
    c.Status = "APPROVED"
}

func (c *Claim) Reject() {
    // TODO: add business rules for rejection
    c.Status = "REJECTED"
}
