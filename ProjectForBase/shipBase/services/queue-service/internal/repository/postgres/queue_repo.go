package postgres

import (
	"context"

	"github.com/AbramovRoman/boatbase-queue/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type QueueRepo struct {
	pool *pgxpool.Pool
}

func NewQueueRepo(pool *pgxpool.Pool) *QueueRepo {
	return &QueueRepo{pool: pool}
}

func (q *QueueRepo) AddToQueue(ctx context.Context, item *domain.QueueItem) error {
	sql := `INSERT INTO queue (state_number, trailer_number, return_time, return_date, swimming_area, status)
    VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	err := q.pool.QueryRow(ctx, sql, item.StateNumber,
		item.TrailerNumber,
		item.ReturnTime,
		item.ReturnDate,
		item.SwimmingArea,
		item.Status,
	).Scan(&item.ID)
	if err != nil {
		return err
	}
	return nil
}
func (q *QueueRepo) GetQueue(ctx context.Context) ([]domain.QueueItem, error) {
	rows, err := q.pool.Query(ctx, `SELECT id, state_number, trailer_number, return_time, return_date, swimming_area, status, created_at FROM queue ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.QueueItem
	for rows.Next() {
		var item domain.QueueItem
		err := rows.Scan(&item.ID, &item.StateNumber, &item.TrailerNumber, &item.ReturnTime, &item.ReturnDate, &item.SwimmingArea, &item.Status, &item.CreatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
func (q *QueueRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	_, err := q.pool.Exec(ctx, `UPDATE queue SET status = $1 WHERE id = $2`, status, id)
	return err
}
