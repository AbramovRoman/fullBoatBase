package usecase

import (
	"context"

	errors "github.com/AbramovRoman/boatbase-errors"
	"github.com/AbramovRoman/boatbase-gateway/internal/domain"
)

type AuthUseCase struct {
	authRepo         domain.AuthRepository
	adminStateNumber string
}

func NewAuthUseCase(authRepo domain.AuthRepository, adminStateNumber string) *AuthUseCase {
	return &AuthUseCase{
		authRepo:         authRepo,
		adminStateNumber: adminStateNumber,
	}
}

func (a *AuthUseCase) Login(stateNumber, trailerNumber string) (*domain.Session, error) {
	boat, err := a.authRepo.FindBoat(context.Background(), stateNumber, trailerNumber)
	if err != nil {
		return nil, &errors.BoatNotFoundError{StateNumber: stateNumber}
	}

	role := "user"
	if stateNumber == a.adminStateNumber {
		role = "admin"
	}

	session := &domain.Session{
		Token:         "some-token",
		StateNumber:   boat.StateNumber,
		OwnerFullName: boat.OwnerFullName,
		Role:          role,
	}
	return session, nil
}
