package usecase

import (
	"context"
	"strings"

	errors "github.com/AbramovRoman/boatbase-errors"
	"github.com/AbramovRoman/boatbase-queue/internal/domain"
)

const (
	StatusWaitingLaunch = "waiting_launch"
	StatusWaitingLift   = "waiting_lift"
	StatusOnWater       = "on_water"
	StatusOnBase        = "on_base"
)

type QueueUseCase struct {
	queueRepo domain.QueueRepository
}

func statusKind(status string) string {
	value := strings.ToLower(status)
	switch {
	case value == StatusOnWater || strings.Contains(value, "water") || strings.Contains(value, "вод") || strings.Contains(value, "РІРѕРґ"):
		return StatusOnWater
	case value == StatusWaitingLift || strings.Contains(value, "lift") || strings.Contains(value, "под") || strings.Contains(value, "РїРѕРґ"):
		return StatusWaitingLift
	case value == StatusOnBase || strings.Contains(value, "base") || strings.Contains(value, "баз") || strings.Contains(value, "Р±Р°Р·"):
		return StatusOnBase
	default:
		return StatusWaitingLaunch
	}
}

func NewQueueUseCase(queueRepo domain.QueueRepository) *QueueUseCase {
	return &QueueUseCase{queueRepo: queueRepo}
}

func (uc *QueueUseCase) AddLaunchRequest(ctx context.Context, stateNumber, trailerNumber, returnTime, returnDate, swimmingArea string) error {
	queue, err := uc.queueRepo.GetQueue(ctx)
	if err != nil {
		return err
	}

	for _, item := range queue {
		if item.StateNumber != stateNumber {
			continue
		}
		kind := statusKind(item.Status)
		if kind == StatusOnWater {
			return &errors.BoatAlreadyOnWaterError{StateNumber: stateNumber}
		}
		if kind == StatusWaitingLaunch || kind == StatusWaitingLift {
			return &errors.BoatAlreadyInQueueError{StateNumber: stateNumber}
		}
	}

	newItem := &domain.QueueItem{
		StateNumber:   stateNumber,
		TrailerNumber: trailerNumber,
		ReturnTime:    returnTime,
		ReturnDate:    returnDate,
		SwimmingArea:  swimmingArea,
		Status:        StatusWaitingLaunch,
	}

	return uc.queueRepo.AddToQueue(ctx, newItem)
}

func (uc *QueueUseCase) AddLiftRequest(ctx context.Context, stateNumber string) error {
	queue, err := uc.queueRepo.GetQueue(ctx)
	if err != nil {
		return err
	}

	for _, item := range queue {
		if item.StateNumber != stateNumber {
			continue
		}
		kind := statusKind(item.Status)
		if kind == StatusWaitingLaunch || kind == StatusWaitingLift {
			return &errors.BoatAlreadyInQueueError{StateNumber: stateNumber}
		}
		if kind == StatusOnWater {
			return uc.queueRepo.UpdateStatus(ctx, item.ID, StatusWaitingLift)
		}
	}

	newItem := &domain.QueueItem{
		StateNumber:   stateNumber,
		TrailerNumber: "-",
		ReturnTime:    "-",
		ReturnDate:    "-",
		SwimmingArea:  "-",
		Status:        StatusWaitingLift,
	}
	return uc.queueRepo.AddToQueue(ctx, newItem)
}

func (uc *QueueUseCase) GetQueue(ctx context.Context) ([]domain.QueueItem, error) {
	return uc.queueRepo.GetQueue(ctx)
}

func (uc *QueueUseCase) UpdateStatus(ctx context.Context, id int, status string) error {
	return uc.queueRepo.UpdateStatus(ctx, id, status)
}
