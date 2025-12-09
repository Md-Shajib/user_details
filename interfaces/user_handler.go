package interfaces

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"user-details/usecase"
)

type UserHandler struct {
	service *usecase.UserService
}

func NewUserHandler(s *usecase.UserService) *UserHandler {
	return &UserHandler{service: s}
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Hitting", " ", "/users")
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	user, err := h.service.GetUser(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(user)
}