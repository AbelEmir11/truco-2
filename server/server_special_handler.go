package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"yourmodule/truco"
)

type PlaySpecialRequest struct {
	PlayerID int                `json:"player_id"`
	SpecialID string            `json:"special_id"`
	Target   truco.Target       `json:"target"`
}

func (s *Server) PlaySpecialHandler(w http.ResponseWriter, r *http.Request) {
	var req PlaySpecialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest); return
	}

	// validar sesión/jugador según tu auth (ejemplo mínimo)
	// playerID := getPlayerIDFromSession(r)
	// if playerID != req.PlayerID { http.Error(... ) }

	sc, err := truco.FindSpecialByID(s.SpecialCards, req.SpecialID)
	if err != nil {
		http.Error(w, "special not found", http.StatusNotFound); return
	}

	err = s.Engine.ApplySpecialCard(req.PlayerID, *sc, &req.Target)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict); return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"ok":true}`))
}
