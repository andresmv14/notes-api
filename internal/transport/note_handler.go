// Package transport traduce entre HTTP y el servicio de notas. No contiene

package transport

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"notes-in-memory/internal/model"
	"notes-in-memory/internal/service"
	"notes-in-memory/internal/store"
)

const maxBodyBytes = 64 << 10

type errorResponse struct {
	Error string `json:"error"`
}

type NoteHandler struct {
	service *service.Service
}

func New(s *service.Service) *NoteHandler {
	return &NoteHandler{service: s}
}

// Routes monta las rutas y devuelve el handler raíz.

func (h *NoteHandler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", h.listar)
	mux.HandleFunc("POST /notes", h.crear)
	mux.HandleFunc("GET /notes/{id}", h.obtener)
	mux.HandleFunc("PUT /notes/{id}", h.actualizar)
	mux.HandleFunc("DELETE /notes/{id}", h.eliminar)

	return logRequests(jsonErrors(mux))
}

func (h *NoteHandler) listar(w http.ResponseWriter, r *http.Request) {
	notes, err := h.service.ObtenTodasLasNotas()
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, notes)
}

func (h *NoteHandler) crear(w http.ResponseWriter, r *http.Request) {
	note, ok := decodeNote(w, r)
	if !ok {
		return
	}

	creada, err := h.service.CrearNota(note)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	w.Header().Set("Location", "/notes/"+strconv.Itoa(creada.ID))
	writeJSON(w, http.StatusCreated, creada)
}

func (h *NoteHandler) obtener(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	note, err := h.service.ObtenNotaPorID(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, note)
}

func (h *NoteHandler) actualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	note, ok := decodeNote(w, r)
	if !ok {
		return
	}

	actualizada, err := h.service.UpdateNote(id, note)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, actualizada)
}

func (h *NoteHandler) eliminar(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	if err := h.service.Delete(id); err != nil {
		writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "el id debe ser un entero positivo")
		return 0, false
	}

	return id, true
}

func decodeNote(w http.ResponseWriter, r *http.Request) (model.Notes, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	var note model.Notes
	if err := json.NewDecoder(r.Body).Decode(&note); err != nil {
		writeError(w, http.StatusBadRequest, "cuerpo JSON inválido: "+err.Error())
		return model.Notes{}, false
	}

	return note, true
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrTituloVacio), errors.Is(err, service.ErrTituloLargo):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		log.Printf("error no controlado: %v", err)
		writeError(w, http.StatusInternalServerError, "error interno")
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("escribiendo respuesta JSON: %v", err)
	}
}
