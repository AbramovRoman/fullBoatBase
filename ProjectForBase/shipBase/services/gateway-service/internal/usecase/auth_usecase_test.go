package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/AbramovRoman/boatbase-gateway/internal/domain"
	"github.com/AbramovRoman/boatbase-gateway/internal/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockAuthRepo struct {
	mock.Mock
}

func (m *MockAuthRepo) FindBoat(ctx context.Context, stateNumber, trailerNumber string) (*domain.Boat, error) {
	args := m.Called(ctx, stateNumber, trailerNumber)
	return args.Get(0).(*domain.Boat), args.Error(1)
}

func TestLogin_Success(t *testing.T) {
	mockRepo := new(MockAuthRepo)
	mockRepo.On("FindBoat", mock.Anything, "A123MM", "123").Return(&domain.Boat{
		StateNumber:   "A123MM",
		OwnerFullName: "Иванов",
	}, nil)

	uc := usecase.NewAuthUseCase(mockRepo, "A123MM")
	session, err := uc.Login("A123MM", "123")

	assert.NoError(t, err)
	assert.Equal(t, "admin", session.Role)
	assert.Equal(t, "Иванов", session.OwnerFullName)
}
func TestLogin_NotFound(t *testing.T) {
	mockRepo := new(MockAuthRepo)
	mockRepo.On("FindBoat", mock.Anything, "B999BB", "999").Return((*domain.Boat)(nil), errors.New("not found"))

	uc := usecase.NewAuthUseCase(mockRepo, "A123MM")
	_, err := uc.Login("B999BB", "999")

	assert.Error(t, err)
}
func TestLogin_AsUser(t *testing.T) {
	mockRepo := new(MockAuthRepo)
	mockRepo.On("FindBoat", mock.Anything, "B999BB", "999").Return(&domain.Boat{
		StateNumber:   "B999BB",
		OwnerFullName: "Петров",
	}, nil)

	uc := usecase.NewAuthUseCase(mockRepo, "A123MM")
	session, err := uc.Login("B999BB", "999")

	assert.NoError(t, err)
	assert.Equal(t, "user", session.Role)
}
func TestLogin_AdminRole(t *testing.T) {
	mockRepo := new(MockAuthRepo)
	mockRepo.On("FindBoat", mock.Anything, "A123MM", "123").Return(&domain.Boat{
		StateNumber:   "A123MM",
		OwnerFullName: "Иванов",
	}, nil)

	uc := usecase.NewAuthUseCase(mockRepo, "A123MM")
	session, err := uc.Login("A123MM", "123")

	assert.NoError(t, err)
	assert.Equal(t, "admin", session.Role)
}
