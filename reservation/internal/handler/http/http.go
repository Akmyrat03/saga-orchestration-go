package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/Akmyrat03/hotel_reservation/reservation/internal/controller/reservation"
	"github.com/Akmyrat03/hotel_reservation/reservation/pkg/model"
	"github.com/julienschmidt/httprouter"
)

type Handler struct {
	ctrl *reservation.Controller
}

func New(ctrl *reservation.Controller) *httprouter.Router {
	h := Handler{ctrl: ctrl}

	router := httprouter.New()

	router.POST("/api/v1/reservation", h.Create)

	return router
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
	w.Header().Set("Content-Type", "application/json")

	var cmd model.ReservationCmd
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "Malformed JSON", http.StatusBadRequest)
		return
	}

	v, err := h.ctrl.PostReservation(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	locationURL := &url.URL{
		Scheme: "http",
		Host:   r.Host,
		Path:   fmt.Sprintf("%s/%s", r.URL.Path, v.ID),
	}

	w.Header().Set("Location", locationURL.String())
	w.Header().Set("Retry-After", "0.5")

	w.WriteHeader(http.StatusAccepted)
}
