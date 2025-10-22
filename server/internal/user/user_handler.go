package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Handler struct {
	service Service
}

type ErrorResponse struct {
	Message string
}

func NewHandler(s Service) *Handler {
	return &Handler{
		service: s,
	}
}

func ResponseWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ErrorResponse{Message: message})
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var userReq CreateUserReq
	err := json.NewDecoder(r.Body).Decode(&userReq)
	if err != nil {
		ResponseWithError(w, http.StatusBadRequest, "Invalid Request")
		return
	}

	resp, err := h.service.CreateUser(r.Context(), &userReq)
	if err != nil {
		fmt.Printf("Create User Error: %v", err)
		ResponseWithError(w, http.StatusInternalServerError, "Error in creating user")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var loginReq LoginReq
	err := json.NewDecoder(r.Body).Decode(&loginReq)
	if err != nil {
		fmt.Printf("login user Error: %v", err)
		ResponseWithError(w, http.StatusInternalServerError, "Error in creating user")
		return
	}

	resp, err := h.service.Login(r.Context(), &loginReq)
	if err != nil {
		fmt.Printf("login user Error: %v", err)
		ResponseWithError(w, http.StatusInternalServerError, "Error loggin in user")
		return
	}

	cookie := &http.Cookie{
		Name:     "jwt",
		Value:    resp.Token,
		Path:     "/",
		Domain:   r.Host,
		Expires:  time.Now().Add(time.Hour * 24),
		MaxAge:   60 * 60 * 24,
		HttpOnly: true,
		Secure:   false,
	}

	http.SetCookie(w, cookie)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// Remove cookie by setting MaxAge negative / Expires in the past
	cookie := &http.Cookie{
		Name:     "jwt",
		Value:    "",
		Path:     "/",
		Domain:   "localhost",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
	}
	http.SetCookie(w, cookie)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "logout successful"})
}
