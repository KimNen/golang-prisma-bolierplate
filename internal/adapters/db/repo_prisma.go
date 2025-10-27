package db

import (
    "context"
    "time"

    "myapp/internal/domain"
    "myapp/internal/ports"
    pg "myapp/internal/adapters/db/prisma/client"
)

type claimRepoPrisma struct {
    client *pg.PrismaClient
}

func NewClaimRepositoryPrisma(c *pg.PrismaClient) ports.ClaimRepository {
    return &claimRepoPrisma{client: c}
}

func (r *claimRepoPrisma) GetByID(ctx context.Context, id string) (*domain.Claim, error) {
    rec, err := r.client.Claim.FindUnique(
        pg.Claim.ID.Equals(id),
    ).Exec(ctx)
    if err != nil {
        return nil, err
    }
    return &domain.Claim{
        ID:        rec.ID,
        Title:     rec.Title,
        Amount:    int64(rec.Amount),
        Status:    rec.Status,
        CreatedAt: rec.CreatedAt,
        UpdatedAt: rec.UpdatedAt,
    }, nil
}

func (r *claimRepoPrisma) Save(ctx context.Context, c *domain.Claim) error {
    now := time.Now()
    if c.ID == "" {
        _, err := r.client.Claim.CreateOne(
            pg.Claim.Title.Set(c.Title),
            pg.Claim.Amount.Set(c.Amount),
            pg.Claim.Status.Set(c.Status),
            pg.Claim.CreatedAt.Set(now),
        ).Exec(ctx)
        return err
    }
    _, err := r.client.Claim.
        UpdateOne(pg.Claim.ID.Equals(c.ID)).
        SetTitle(c.Title).
        SetAmount(c.Amount).
        SetStatus(c.Status).
        Exec(ctx)
    return err
}

func (r *claimRepoPrisma) List(ctx context.Context, limit, offset int) ([]*domain.Claim, error) {
    res, err := r.client.Claim.FindMany().Take(limit).Skip(offset).Exec(ctx)
    if err != nil {
        return nil, err
    }
    out := make([]*domain.Claim, 0, len(res))
    for _, rec := range res {
        out = append(out, &domain.Claim{
            ID:        rec.ID,
            Title:     rec.Title,
            Amount:    int64(rec.Amount),
            Status:    rec.Status,
            CreatedAt: rec.CreatedAt,
            UpdatedAt: rec.UpdatedAt,
        })
    }
    return out, nil
}
