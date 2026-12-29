package domain

import "context"

type Boat struct {
	ID            int    `json:"id"`
	StateNumber   string `json:"state_number"`    //гос номер лодки
	TrailerNumber string `json:"trailer_number"`  //номер прицепа
	OwnerFullName string `json:"owner_full_name"` //ФИО владельца
}

type BoatRepository interface {
	FindByStateAndTrailer(ctx context.Context, stateNumber, trailerNumber string) (*Boat, error)
	Create(ctx context.Context, boat *Boat) error
	FindByStateNumber(ctx context.Context, stateNumber string) (*Boat, error)
}
