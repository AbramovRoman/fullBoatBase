package domain

import "context"

// Session это данные, которые вернём пользователю после входа
type Session struct {
	Token         string
	StateNumber   string
	OwnerFullName string
	Role          string
}

type AuthRepository interface {
	FindBoat(ctx context.Context, stateNumber string, trailerNumber string) (*Boat, error)
}
