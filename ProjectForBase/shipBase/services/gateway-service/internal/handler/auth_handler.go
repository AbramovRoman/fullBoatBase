package handler

import (
	"encoding/json"
	"net/http"

	"github.com/AbramovRoman/boatbase-gateway/internal/usecase"
	models "github.com/AbramovRoman/boatbase-models"
)

type AuthHandler struct {
	authUseCase *usecase.AuthUseCase
}

func NewAuthHandler(authUseCase *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{authUseCase: authUseCase}
}

// @Summary Вход в систему
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} models.Session
// @Failure 401
// @Router /api/auth/login [post]
// @Param request body object true "JSON с полями state_number и trailer_number"
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	session, err := h.authUseCase.Login(req.StateNumber, req.TrailerNumber)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)

}
