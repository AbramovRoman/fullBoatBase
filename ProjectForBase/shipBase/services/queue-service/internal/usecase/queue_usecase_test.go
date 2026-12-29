package usecase_test

import (
	"context"
	"testing"

	"github.com/AbramovRoman/boatbase-queue/internal/domain"
	"github.com/AbramovRoman/boatbase-queue/internal/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockQueueRepo struct {
	mock.Mock
}

func (m *MockQueueRepo) AddToQueue(ctx context.Context, item *domain.QueueItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockQueueRepo) GetQueue(ctx context.Context) ([]domain.QueueItem, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.QueueItem), args.Error(1)
}

func (m *MockQueueRepo) UpdateStatus(ctx context.Context, id int, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func TestAddLaunchRequestSuccess(t *testing.T) {
	mockRepo := new(MockQueueRepo)
	mockRepo.On("GetQueue", mock.Anything).Return([]domain.QueueItem{}, nil)
	mockRepo.On("AddToQueue", mock.Anything, mock.MatchedBy(func(item *domain.QueueItem) bool {
		return item.Status == usecase.StatusWaitingLaunch
	})).Return(nil)

	uc := usecase.NewQueueUseCase(mockRepo)
	err := uc.AddLaunchRequest(context.Background(), "A123MM", "123", "18:00", "27.05.2026", "Акватория")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestAddLaunchRequestAlreadyOnWater(t *testing.T) {
	mockRepo := new(MockQueueRepo)
	mockRepo.On("GetQueue", mock.Anything).Return([]domain.QueueItem{
		{StateNumber: "A123MM", Status: usecase.StatusOnWater},
	}, nil)

	uc := usecase.NewQueueUseCase(mockRepo)
	err := uc.AddLaunchRequest(context.Background(), "A123MM", "123", "18:00", "27.05.2026", "Акватория")

	assert.Error(t, err)
}

func TestAddLiftRequestCreatesNewQueueItem(t *testing.T) {
	mockRepo := new(MockQueueRepo)
	mockRepo.On("GetQueue", mock.Anything).Return([]domain.QueueItem{}, nil)
	mockRepo.On("AddToQueue", mock.Anything, mock.MatchedBy(func(item *domain.QueueItem) bool {
		return item.StateNumber == "A123MM" && item.Status == usecase.StatusWaitingLift
	})).Return(nil)

	uc := usecase.NewQueueUseCase(mockRepo)
	err := uc.AddLiftRequest(context.Background(), "A123MM")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestAddLiftRequestMovesBoatFromWaterToLiftQueue(t *testing.T) {
	mockRepo := new(MockQueueRepo)
	mockRepo.On("GetQueue", mock.Anything).Return([]domain.QueueItem{
		{ID: 1, StateNumber: "A123MM", Status: usecase.StatusOnWater},
	}, nil)
	mockRepo.On("UpdateStatus", mock.Anything, 1, usecase.StatusWaitingLift).Return(nil)

	uc := usecase.NewQueueUseCase(mockRepo)
	err := uc.AddLiftRequest(context.Background(), "A123MM")

	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
