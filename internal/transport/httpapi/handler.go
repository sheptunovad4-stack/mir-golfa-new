package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"example.com/go-sqlite-template/internal/application"
)

// Handler связывает HTTP-запросы с сервисом.
type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"name": "Go + SQLite: учебный шаблон",
			"routes": []string{
				"GET /health",
				"GET /api/news",
				"GET /api/tournaments",
				"GET /api/players",
				"GET /api/venues",
				"GET /api/countries",
				"GET /api/participations",
				"GET /api/rounds",
				"GET /api/results-by-hole",
				"GET /api/tournaments/{id}/results",
			},
		})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Получаем данные из SQLite и возвращаем JSON.
	mux.HandleFunc("GET /api/news", h.listNews)
	mux.HandleFunc("GET /api/tournaments", h.listTournaments)
	mux.HandleFunc("GET /api/players", h.listPlayers)
	mux.HandleFunc("GET /api/venues", h.listVenues)
	mux.HandleFunc("GET /api/countries", h.listCountries)
	mux.HandleFunc("GET /api/participations", h.listParticipations)
	mux.HandleFunc("GET /api/rounds", h.listRounds)
	mux.HandleFunc("GET /api/results-by-hole", h.listResultsByHole)
	mux.HandleFunc("GET /api/tournaments/{id}/results", h.tournamentResults)

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
	})

	return mux
}

func (h *Handler) listNews(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListNews(r.Context())
	respond(w, data, err)
}

func (h *Handler) listTournaments(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListTournaments(r.Context())
	respond(w, data, err)
}

func (h *Handler) listPlayers(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListPlayers(r.Context())
	respond(w, data, err)
}

func (h *Handler) listVenues(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListVenues(r.Context())
	respond(w, data, err)
}

func (h *Handler) listCountries(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListCountries(r.Context())
	respond(w, data, err)
}

func (h *Handler) listParticipations(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListParticipations(r.Context())
	respond(w, data, err)
}

func (h *Handler) listRounds(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListRounds(r.Context())
	respond(w, data, err)
}

func (h *Handler) listResultsByHole(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListResultsByHole(r.Context())
	respond(w, data, err)
}

func (h *Handler) tournamentResults(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid tournament id"})
		return
	}
	data, err := h.service.ListTournamentResults(r.Context(), id)
	respond(w, data, err)
}

func respond(w http.ResponseWriter, data any, err error) {
	if err != nil {
		log.Printf("ошибка: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "internal server error",
		})
		return
	}
	writeJSON(w, http.StatusOK, data)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		log.Printf("ошибка JSON: %v", err)
	}
}
