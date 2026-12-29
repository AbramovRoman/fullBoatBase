package postgres

import (
	"context"

	"github.com/AbramovRoman/boatbase-gateway/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BoatRepo struct {
	pool *pgxpool.Pool
}

func NewBoatRepo(pool *pgxpool.Pool) *BoatRepo {
	return &BoatRepo{pool: pool}
}

func (r *BoatRepo) FindByStateAndTrailer(ctx context.Context, stateNumber, trailerNumber string) (*domain.Boat, error) {
	boat := &domain.Boat{}

	sql := `SELECT id, state_number, trailer_number, owner_full_name	
	       FROM boats
	       WHERE state_number = $1 AND trailer_number = $2`
	err := r.pool.QueryRow(ctx, sql, stateNumber, trailerNumber).Scan(
		&boat.ID, &boat.StateNumber, &boat.TrailerNumber, &boat.OwnerFullName)
	if err != nil {
		return nil, err
	}
	return boat, nil
}

func (r *BoatRepo) Create(ctx context.Context, boat *domain.Boat) error {
	sql := `INSERT INTO boats (state_number, trailer_number, owner_full_name) 
          VALUES ($1, $2, $3) RETURNING id`
	err := r.pool.QueryRow(ctx, sql, boat.StateNumber, boat.TrailerNumber, boat.OwnerFullName).Scan(&boat.ID)
	if err != nil {
		return err
	}
	return nil
}
func (r *BoatRepo) FindByStateNumber(ctx context.Context, stateNumber string) (*domain.Boat, error) {
	boat := &domain.Boat{}
	sql := `SELECT id, state_number, trailer_number, owner_full_name
            FROM boats
            WHERE state_number = $1`
	err := r.pool.QueryRow(ctx, sql, stateNumber).Scan(&boat.ID, &boat.StateNumber,
		&boat.TrailerNumber, &boat.OwnerFullName)
	if err != nil {
		return nil, err
	}
	return boat, nil
}
