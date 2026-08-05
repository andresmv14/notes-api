package transport

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

// logRequests registra método, ruta, estado y duración de cada petición.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Microsecond))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// jsonErrors reescribe en JSON los errores que genera el propio ServeMux: su
// 404 y su 405 salen en texto plano, y el enunciado pide que toda respuesta de
// error sea JSON.
func jsonErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&jsonErrorWriter{ResponseWriter: w}, r)
	})
}

type jsonErrorWriter struct {
	http.ResponseWriter
	replaced bool
}

// WriteHeader sustituye el cuerpo solo cuando la respuesta no viene ya marcada
// como JSON; así no pisa los 404 que escriben los handlers, que ya traen su
// propio mensaje. La cabecera Allow que puso el mux en el 405 se conserva.
func (w *jsonErrorWriter) WriteHeader(status int) {
	esErrorDelMux := (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) &&
		!strings.HasPrefix(w.Header().Get("Content-Type"), "application/json")

	if !esErrorDelMux {
		w.ResponseWriter.WriteHeader(status)
		return
	}

	msg := "ruta no encontrada"
	if status == http.StatusMethodNotAllowed {
		msg = "método no permitido en esta ruta"
	}

	w.replaced = true
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.ResponseWriter.WriteHeader(status)

	if err := json.NewEncoder(w.ResponseWriter).Encode(errorResponse{Error: msg}); err != nil {
		log.Printf("escribiendo respuesta JSON: %v", err)
	}
}

// Write descarta el texto plano que el mux escribe después de su WriteHeader:
// el cuerpo JSON ya salió.
func (w *jsonErrorWriter) Write(b []byte) (int, error) {
	if w.replaced {
		return len(b), nil
	}
	return w.ResponseWriter.Write(b)
}
