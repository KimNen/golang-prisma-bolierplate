package application

import (
    "context"
    "errors"
    "myapp/internal/domain"
    "myapp/internal/ports"
)

type ClaimService struct {
    repo ports.ClaimRepository
}

func NewClaimService(repo ports.ClaimRepository) *ClaimService {
    return &ClaimService{repo: repo}
}

func (s *ClaimService) Get(ctx context.Context, id string) (*domain.Claim, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *ClaimService) Create(ctx context.Context, c *domain.Claim) (*domain.Claim, error) {
    if c.Title == "" {
        return nil, errors.New("title required")
    }
    if c.Status == "" {
        c.Status = "PENDING"
    }
    if err := s.repo.Save(ctx, c); err != nil {
        return nil, err
    }
    return c, nil
}

func (s *ClaimService) Approve(ctx context.Context, id string) (*domain.Claim, error) {
    c, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }
    c.Approve()
    if err := s.repo.Save(ctx, c); err != nil {
        return nil, err
    }
    return c, nil
}
