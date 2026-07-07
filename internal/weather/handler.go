package weather

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetWeather(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	latParam := r.URL.Query().Get("lat")
	if latParam == "" {
		latParam = r.URL.Query().Get("latitude")
	}

	lonParam := r.URL.Query().Get("lon")
	if lonParam == "" {
		lonParam = r.URL.Query().Get("longitude")
	}

	if latParam == "" || lonParam == "" {
		writeJSONError(w, http.StatusBadRequest, "latitude and longitude parameters are required")
		return
	}

	lat, err := strconv.ParseFloat(latParam, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid latitude format")
		return
	}

	lon, err := strconv.ParseFloat(lonParam, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid longitude format")
		return
	}

	res, err := h.service.GetForecastForCoords(r.Context(), lat, lon)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
