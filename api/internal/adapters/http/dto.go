package http

import "ebanx/api/internal/domain"

type eventRequest struct {
	Type        string `json:"type"`
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Amount      int    `json:"amount"`
}

type eventResponse struct {
	Origin      *accountResponse `json:"origin,omitempty"`
	Destination *accountResponse `json:"destination,omitempty"`
}

type accountResponse struct {
	ID      string `json:"id"`
	Balance int    `json:"balance"`
}

func toResponse(account domain.Account) *accountResponse {
	return &accountResponse{ID: account.ID, Balance: account.Balance}
}
