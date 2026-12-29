package handler

import (
	"encoding/json"
	"net/http"

	"github.com/AbramovRoman/boatbase-gateway/internal/usecase"
)

type BoatHandler struct {
	boatUseCase *usecase.BoatUseCase
}

func NewBoatHandler(boatUseCase *usecase.BoatUseCase) *BoatHandler {
	return &BoatHandler{boatUseCase: boatUseCase}
}

// @Summary Поиск лодки
// @Tags admin
// @Accept json
// @Produce json
// @Success 200 {object} object
// @Failure 404 {object} object
// @Router /api/admin/boat/lookup [post]
// @Param request body object true "JSON с полем state_number"
func (h *BoatHandler) LookupBoat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StateNumber string `json:"state_number"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	boat, err := h.boatUseCase.GetBoatByStateNumber(r.Context(), req.StateNumber)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(boat)
}
