package usecase_test

import (
	"context"
	"testing"

	"github.com/AbramovRoman/boatbase-gateway/internal/domain"
	"github.com/AbramovRoman/boatbase-gateway/internal/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockBoatRepo struct {
	mock.Mock
}

func (m *MockBoatRepo) FindByStateAndTrailer(ctx context.Context, sn, tn string) (*domain.Boat, error) {
	args := m.Called(ctx, sn, tn)
	return args.Get(0).(*domain.Boat), args.Error(1)
}

func (m *MockBoatRepo) FindByStateNumber(ctx context.Context, sn string) (*domain.Boat, error) {
	args := m.Called(ctx, sn)
	return args.Get(0).(*domain.Boat), args.Error(1)
}

func (m *MockBoatRepo) Create(ctx context.Context, boat *domain.Boat) error {
	args := m.Called(ctx, boat)
	return args.Error(0)
}

func TestGetBoatByStateNumber_Success(t *testing.T) {
	mockRepo := new(MockBoatRepo)
	mockRepo.On("FindByStateNumber", mock.Anything, "A123MM").Return(&domain.Boat{
		StateNumber: "A123MM",
	}, nil)

	uc := usecase.NewBoatUseCase(mockRepo)
	boat, err := uc.GetBoatByStateNumber(context.Background(), "A123MM")

	assert.NoError(t, err)
	assert.NotNil(t, boat)
}
