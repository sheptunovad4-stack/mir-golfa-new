package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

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
				"GET /api/examples",
			},
		})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Пример: получаем данные из SQLite и возвращаем JSON.
	mux.HandleFunc("GET /api/examples", h.listExamples)

	// TODO: добавьте здесь GET /api/players, GET /api/tournaments и т. д.
	// Для каждого маршрута напишите обработчик по образцу listExamples.

	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
	})

	return mux
}

func (h *Handler) listExamples(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ListExamples(r.Context())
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
