package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"ebanx/api/internal/application"
	"ebanx/api/internal/domain"
)

var errInvalidRequest = errors.New("invalid request")

type Handler struct {
	service *application.AccountService
}

func NewHandler(service *application.AccountService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /reset", h.reset)
	mux.HandleFunc("GET /balance", h.balance)
	mux.HandleFunc("POST /event", h.event)
	return mux
}

func (h *Handler) reset(w http.ResponseWriter, _ *http.Request) {
	h.service.Reset()
	writeText(w, http.StatusOK, "OK")
}

func (h *Handler) balance(w http.ResponseWriter, r *http.Request) {
	balance, err := h.service.GetBalance(r.URL.Query().Get("account_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeText(w, http.StatusOK, balance)
}

func (h *Handler) event(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, errInvalidRequest)
		return
	}

	switch req.Type {
	case "deposit":
		destination, err := h.service.Deposit(req.Destination, req.Amount)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, eventResponse{Destination: toResponse(destination)})

	case "withdraw":
		origin, err := h.service.Withdraw(req.Origin, req.Amount)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, eventResponse{Origin: toResponse(origin)})

	case "transfer":
		origin, destination, err := h.service.Transfer(req.Origin, req.Destination, req.Amount)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, eventResponse{Origin: toResponse(origin), Destination: toResponse(destination)})

	default:
		writeError(w, errInvalidRequest)
	}
}

func writeError(w http.ResponseWriter, err error) {
	writeText(w, statusFor(err), 0)
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrAccountNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidAccountID), errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrSameAccount), errors.Is(err, errInvalidRequest):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInsufficientFunds):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

func writeText(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprint(w, body)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
