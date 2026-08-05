package transport

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"notes-in-memory/internal/model"
	"notes-in-memory/internal/service"
	"notes-in-memory/internal/store"
)

func newTestHandler() http.Handler {
	return New(service.New(store.New())).Routes()
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	return rec
}

func crearNota(t *testing.T, h http.Handler, title string) model.Notes {
	t.Helper()

	rec := do(t, h, http.MethodPost, "/notes", fmt.Sprintf(`{"title":%q,"content":"contenido"}`, title))
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /notes = %d, quiero 201 (cuerpo: %s)", rec.Code, rec.Body)
	}

	var nota model.Notes
	if err := json.Unmarshal(rec.Body.Bytes(), &nota); err != nil {
		t.Fatalf("respuesta no es JSON: %v", err)
	}

	return nota
}

func TestCrearNota(t *testing.T) {
	h := newTestHandler()

	rec := do(t, h, http.MethodPost, "/notes", `{"title":"primera","content":"hola"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, quiero 201", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}

	var nota model.Notes
	if err := json.Unmarshal(rec.Body.Bytes(), &nota); err != nil {
		t.Fatalf("respuesta no es JSON: %v", err)
	}
	if nota.ID == 0 {
		t.Error("la nota creada no trae ID")
	}
	if nota.Fecha.IsZero() {
		t.Error("la nota creada no trae fecha")
	}
	if want := fmt.Sprintf("/notes/%d", nota.ID); rec.Header().Get("Location") != want {
		t.Errorf("Location = %q, quiero %q", rec.Header().Get("Location"), want)
	}
}

func TestCrearNotaErrores(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"json invalido", `{no es json`},
		{"cuerpo vacio", ``},
		{"titulo ausente", `{"content":"solo contenido"}`},
		{"titulo vacio", `{"title":""}`},
		{"titulo solo espacios", `{"title":"    "}`},
		{"titulo de 121 caracteres", fmt.Sprintf(`{"title":%q}`, strings.Repeat("a", 121))},
		{"tipo equivocado", `{"title":123}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, newTestHandler(), http.MethodPost, "/notes", tt.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, quiero 400 (cuerpo: %s)", rec.Code, rec.Body)
			}
			if msg := errorDe(t, rec); msg == "" {
				t.Error("el error no trae mensaje")
			}
		})
	}
}

func TestListarNotas(t *testing.T) {
	h := newTestHandler()

	rec := do(t, h, http.MethodGet, "/notes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quiero 200", rec.Code)
	}

	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("lista vacía = %q, quiero []", got)
	}

	crearNota(t, h, "una")
	crearNota(t, h, "otra")

	rec = do(t, h, http.MethodGet, "/notes", "")
	var notas []model.Notes
	if err := json.Unmarshal(rec.Body.Bytes(), &notas); err != nil {
		t.Fatalf("respuesta no es JSON: %v", err)
	}
	if len(notas) != 2 {
		t.Errorf("hay %d notas, quiero 2", len(notas))
	}
}

func TestObtenerNota(t *testing.T) {
	h := newTestHandler()
	creada := crearNota(t, h, "buscada")

	rec := do(t, h, http.MethodGet, fmt.Sprintf("/notes/%d", creada.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quiero 200", rec.Code)
	}

	var nota model.Notes
	if err := json.Unmarshal(rec.Body.Bytes(), &nota); err != nil {
		t.Fatalf("respuesta no es JSON: %v", err)
	}
	if nota.ID != creada.ID || nota.Title != "buscada" {
		t.Errorf("nota = %+v, quiero la creada %+v", nota, creada)
	}
}

func TestActualizarNota(t *testing.T) {
	h := newTestHandler()
	creada := crearNota(t, h, "antes")

	rec := do(t, h, http.MethodPut, fmt.Sprintf("/notes/%d", creada.ID), `{"title":"después","content":"nuevo"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, quiero 200 (cuerpo: %s)", rec.Code, rec.Body)
	}

	var nota model.Notes
	if err := json.Unmarshal(rec.Body.Bytes(), &nota); err != nil {
		t.Fatalf("respuesta no es JSON: %v", err)
	}
	if nota.Title != "después" || nota.Content != "nuevo" {
		t.Errorf("nota = %+v", nota)
	}
	if !nota.Fecha.Equal(creada.Fecha) {
		t.Errorf("la actualización cambió la fecha: %v -> %v", creada.Fecha, nota.Fecha)
	}
}

func TestEliminarNota(t *testing.T) {
	h := newTestHandler()
	creada := crearNota(t, h, "temporal")

	rec := do(t, h, http.MethodDelete, fmt.Sprintf("/notes/%d", creada.ID), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, quiero 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("un 204 no debe traer cuerpo, traía %q", rec.Body)
	}

	rec = do(t, h, http.MethodGet, fmt.Sprintf("/notes/%d", creada.ID), "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("tras borrar, GET = %d, quiero 404", rec.Code)
	}
}

func TestIDInexistenteDevuelve404(t *testing.T) {
	h := newTestHandler()

	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			rec := do(t, h, method, "/notes/9999", `{"title":"x"}`)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, quiero 404", rec.Code)
			}
			if msg := errorDe(t, rec); msg == "" {
				t.Error("el 404 no trae mensaje")
			}
		})
	}
}

func TestIDNoNumericoDevuelve400(t *testing.T) {
	for _, path := range []string{"/notes/abc", "/notes/0", "/notes/-1"} {
		t.Run(path, func(t *testing.T) {
			rec := do(t, newTestHandler(), http.MethodGet, path, "")

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, quiero 400", rec.Code)
			}
		})
	}
}

func TestMetodoNoPermitido(t *testing.T) {
	tests := []struct {
		method string
		path   string
	}{
		{http.MethodDelete, "/notes"},
		{http.MethodPut, "/notes"},
		{http.MethodPost, "/notes/1"},
		{http.MethodPatch, "/notes/1"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := do(t, newTestHandler(), tt.method, tt.path, "")

			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, quiero 405", rec.Code)
			}
			if allow := rec.Header().Get("Allow"); allow == "" {
				t.Error("un 405 debe indicar los métodos válidos en Allow")
			}
			if msg := errorDe(t, rec); msg == "" {
				t.Error("el 405 no trae mensaje")
			}
		})
	}
}

func TestRutaDesconocidaDevuelveJSON(t *testing.T) {
	rec := do(t, newTestHandler(), http.MethodGet, "/no-existe", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, quiero 404", rec.Code)
	}
	if msg := errorDe(t, rec); msg == "" {
		t.Error("el 404 del mux no se tradujo a JSON")
	}
}

// TestPeticionesConcurrentes comprueba el criterio del enunciado: dos

func TestPeticionesConcurrentes(t *testing.T) {
	h := newTestHandler()

	const goroutines = 40
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()

			rec := do(t, h, http.MethodPost, "/notes", fmt.Sprintf(`{"title":"nota %d"}`, g))
			if rec.Code != http.StatusCreated {
				t.Errorf("POST = %d, quiero 201", rec.Code)
				return
			}

			var nota model.Notes
			if err := json.Unmarshal(rec.Body.Bytes(), &nota); err != nil {
				t.Errorf("respuesta no es JSON: %v", err)
				return
			}

			path := fmt.Sprintf("/notes/%d", nota.ID)
			if rec := do(t, h, http.MethodGet, path, ""); rec.Code != http.StatusOK {
				t.Errorf("GET %s = %d, quiero 200", path, rec.Code)
			}
			if rec := do(t, h, http.MethodGet, "/notes", ""); rec.Code != http.StatusOK {
				t.Errorf("GET /notes = %d, quiero 200", rec.Code)
			}
		}(g)
	}

	wg.Wait()

	rec := do(t, h, http.MethodGet, "/notes", "")
	var notas []model.Notes
	if err := json.Unmarshal(rec.Body.Bytes(), &notas); err != nil {
		t.Fatalf("respuesta no es JSON: %v", err)
	}
	if len(notas) != goroutines {
		t.Fatalf("hay %d notas, quiero %d", len(notas), goroutines)
	}

	vistos := make(map[int]bool, len(notas))
	for _, n := range notas {
		if vistos[n.ID] {
			t.Fatalf("el ID %d aparece dos veces", n.ID)
		}
		vistos[n.ID] = true
	}
}

func errorDe(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("los errores deben ser JSON, Content-Type = %q (cuerpo: %s)", ct, rec.Body)
	}

	var resp errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("el error no es JSON válido: %v (cuerpo: %s)", err, rec.Body)
	}

	return resp.Error
}
