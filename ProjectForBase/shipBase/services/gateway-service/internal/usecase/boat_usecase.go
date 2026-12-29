package usecase

import (
	"context"

	errors "github.com/AbramovRoman/boatbase-errors"
	"github.com/AbramovRoman/boatbase-gateway/internal/domain"
)

type BoatUseCase struct {
	boatRepo domain.BoatRepository
}

func NewBoatUseCase(boatRepo domain.BoatRepository) *BoatUseCase {
	return &BoatUseCase{boatRepo: boatRepo}
}
func (b *BoatUseCase) AddBoat(ctx context.Context, stateNumber, trailerNumber, ownerFullName string) error {
	boat := &domain.Boat{
		StateNumber:   stateNumber,
		TrailerNumber: trailerNumber,
		OwnerFullName: ownerFullName,
	}
	return b.boatRepo.Create(ctx, boat)
}

func (b *BoatUseCase) GetBoatByStateNumber(ctx context.Context, stateNumber string) (*domain.Boat, error) {
	boat, err := b.boatRepo.FindByStateNumber(ctx, stateNumber)
	if err != nil {
		return nil, &errors.BoatNotFoundError{StateNumber: stateNumber}
	}
	return boat, nil
}
