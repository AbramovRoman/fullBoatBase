package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"

	models "github.com/AbramovRoman/boatbase-models"
	"github.com/AbramovRoman/boatbase-queue/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

type QueueHandler struct {
	queueUseCase *usecase.QueueUseCase
	clients      map[string]map[*websocket.Conn]struct{}
	mu           sync.RWMutex
}

func NewQueueHandler(queueUseCase *usecase.QueueUseCase) *QueueHandler {
	return &QueueHandler{
		queueUseCase: queueUseCase,
		clients:      make(map[string]map[*websocket.Conn]struct{}),
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (h *QueueHandler) Notifications(w http.ResponseWriter, r *http.Request) {
	stateNumber := r.URL.Query().Get("state_number")
	if stateNumber == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	h.mu.Lock()
	if h.clients[stateNumber] == nil {
		h.clients[stateNumber] = make(map[*websocket.Conn]struct{})
	}
	h.clients[stateNumber][conn] = struct{}{}
	h.mu.Unlock()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			h.mu.Lock()
			delete(h.clients[stateNumber], conn)
			if len(h.clients[stateNumber]) == 0 {
				delete(h.clients, stateNumber)
			}
			h.mu.Unlock()
			conn.Close()
			return
		}
	}
}

func (h *QueueHandler) notify(stateNumber, message string) {
	h.mu.RLock()
	connections := h.clients[stateNumber]
	h.mu.RUnlock()

	for conn := range connections {
		if err := conn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
			h.mu.Lock()
			delete(h.clients[stateNumber], conn)
			h.mu.Unlock()
			conn.Close()
		}
	}
}

func statusKind(status string) string {
	switch status {
	case usecase.StatusOnWater:
		return usecase.StatusOnWater
	case usecase.StatusWaitingLift:
		return usecase.StatusWaitingLift
	case usecase.StatusOnBase:
		return usecase.StatusOnBase
	default:
		return usecase.StatusWaitingLaunch
	}
}

func (h *QueueHandler) notifyNextInQueue(r *http.Request) {
	queue, err := h.queueUseCase.GetQueue(r.Context())
	if err != nil {
		return
	}
	for _, item := range queue {
		switch statusKind(item.Status) {
		case usecase.StatusWaitingLaunch:
			h.notify(item.StateNumber, "Вы следующий на спуск")
			return
		case usecase.StatusWaitingLift:
			h.notify(item.StateNumber, "Вы следующий на подъем")
			return
		}
	}
}

// @Summary Создать заявку на спуск
// @Tags queue
// @Accept json
// @Produce json
// @Param request body object true "Данные заявки"
// @Success 201 {object} object
// @Failure 400 {object} object
// @Failure 409 {object} object
// @Router /api/queue/launch [post]
func (h *QueueHandler) LaunchRequest(w http.ResponseWriter, r *http.Request) {
	var req models.LaunchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	if err := h.queueUseCase.AddLaunchRequest(r.Context(), req.StateNumber, req.TrailerNumber, req.ReturnTime, req.ReturnDate, req.SwimmingArea); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	h.notify(req.StateNumber, "Заявка на спуск создана")
	h.notifyNextInQueue(r)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Заявка на спуск создана"})
}

// @Summary Создать заявку на подъем
// @Tags queue
// @Accept json
// @Produce json
// @Param request body object true "Госномер лодки"
// @Success 201 {object} object
// @Failure 400 {object} object
// @Failure 409 {object} object
// @Router /api/queue/lift [post]
func (h *QueueHandler) LiftRequest(w http.ResponseWriter, r *http.Request) {
	var req models.LiftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	if err := h.queueUseCase.AddLiftRequest(r.Context(), req.StateNumber); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	h.notify(req.StateNumber, "Заявка на подъем создана")
	h.notifyNextInQueue(r)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Заявка на подъем создана"})
}

// @Summary Получить очередь
// @Tags queue
// @Accept json
// @Produce json
// @Success 200 {array} object
// @Router /api/queue [get]
func (h *QueueHandler) GetQueue(w http.ResponseWriter, r *http.Request) {
	queue, err := h.queueUseCase.GetQueue(r.Context())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(queue)
}

// @Summary Обновить статус заявки
// @Tags admin
// @Accept json
// @Produce json
// @Param id path int true "ID заявки"
// @Param request body object true "Новый статус"
// @Success 200 {object} object
// @Router /api/queue/{id} [put]
func (h *QueueHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.queueUseCase.UpdateStatus(r.Context(), id, req.Status); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	queue, _ := h.queueUseCase.GetQueue(r.Context())
	for _, item := range queue {
		if item.ID == id {
			h.notify(item.StateNumber, "Статус обновлен")
			break
		}
	}
	h.notifyNextInQueue(r)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Статус обновлен"})
}

// @Summary Статус лодки в очереди
// @Tags queue
// @Accept json
// @Produce json
// @Param stateNumber path string true "Госномер лодки"
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /api/queue/status/{stateNumber} [get]
func (h *QueueHandler) CheckStatus(w http.ResponseWriter, r *http.Request) {
	stateNumber := chi.URLParam(r, "stateNumber")
	queue, err := h.queueUseCase.GetQueue(r.Context())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	position := 0
	for _, item := range queue {
		kind := statusKind(item.Status)
		if kind == usecase.StatusWaitingLaunch || kind == usecase.StatusWaitingLift {
			position++
		}
		if item.StateNumber != stateNumber {
			continue
		}

		notification := ""
		switch {
		case kind == usecase.StatusOnWater:
			notification = "Лодка на воде"
		case kind == usecase.StatusOnBase:
			notification = "Лодка на базе"
		case position == 1 && kind == usecase.StatusWaitingLift:
			notification = "Вы следующий на подъем"
		case position == 1:
			notification = "Вы следующий на спуск"
		default:
			notification = fmt.Sprintf("Вы в общей очереди, номер %d", position)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"position":     position,
			"status":       item.Status,
			"notification": notification,
		})
		return
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "лодка не найдена в очереди"})
}
