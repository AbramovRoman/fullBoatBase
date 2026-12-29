package domain

import (
	"context"
	"time"
)

type QueueItem struct { //Для админки
	ID            int       `json:"id"`
	StateNumber   string    `json:"state_number"`   //Госномер
	TrailerNumber string    `json:"trailer_number"` //Номер прицепа
	ReturnTime    string    `json:"return_time"`    //Время возвращения
	ReturnDate    string    `json:"return_date"`    //Дата возвращения
	SwimmingArea  string    `json:"swimming_area"`  //Район плавания
	Status        string    `json:"status"`         //Текущий статус лодки
	CreatedAt     time.Time `json:"created_at"`     //Время создания заявки
}

type QueueRepository interface {
	AddToQueue(ctx context.Context, item *QueueItem) error
	GetQueue(ctx context.Context) ([]QueueItem, error)
	UpdateStatus(ctx context.Context, id int, status string) error
}
