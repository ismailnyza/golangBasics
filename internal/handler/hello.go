package handler

import (
	"encoding/json"
	"net/http"
	"simplehttp/internal/service"
)

// HelloHandler is the handler for the hello-world endpoint.
type HelloHandler struct {
	greetingService service.GreetingService
}

// NewHelloHandler creates a new hello handler.
func NewHelloHandler(greetingService service.GreetingService) *HelloHandler {
	return &HelloHandler{
		greetingService: greetingService,
	}
}

// ServeHTTP handles the HTTP request for the hello-world endpoint.
func (h *HelloHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	msg, err := h.greetingService.Greet(name)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid Input"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": msg})
}
