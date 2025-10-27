package ports

import (
    "context"
    "myapp/internal/domain"
)

type ClaimRepository interface {
    GetByID(ctx context.Context, id string) (*domain.Claim, error)
    Save(ctx context.Context, c *domain.Claim) error
    List(ctx context.Context, limit, offset int) ([]*domain.Claim, error)
}
