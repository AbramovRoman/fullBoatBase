package postgres

import (
	"context"

	"github.com/AbramovRoman/boatbase-gateway/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepo struct {
	pool *pgxpool.Pool
}

func NewAuthRepo(pool *pgxpool.Pool) *AuthRepo {
	return &AuthRepo{pool: pool}
}

func (r *AuthRepo) FindBoat(ctx context.Context, stateNumber, trailerNumber string) (*domain.Boat, error) {
	boat := &domain.Boat{}
	sql := `SELECT id, state_number, trailer_number, owner_full_name 
            FROM boats 
            WHERE state_number = $1 AND trailer_number = $2`
	err := r.pool.QueryRow(ctx, sql, stateNumber, trailerNumber).Scan(&boat.ID, &boat.StateNumber,
		&boat.TrailerNumber, &boat.OwnerFullName)
	if err != nil {
		return nil, err
	}
	return boat, nil
}
