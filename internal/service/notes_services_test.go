package service

import (
	"errors"
	"strings"
	"testing"

	"notes-in-memory/internal/model"
	"notes-in-memory/internal/store"
)

func newTestService() *Service {
	return New(store.New())
}

func TestValidacionDelTitulo(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  error
	}{
		{"titulo normal", "Comprar café", nil},
		{"un solo caracter", "x", nil},
		{"exactamente 120", strings.Repeat("a", model.MaxTitleLength), nil},
		{"120 con acentos", strings.Repeat("é", model.MaxTitleLength), nil},
		{"vacio", "", ErrTituloVacio},
		{"solo espacios", "   \t\n ", ErrTituloVacio},
		{"121 caracteres", strings.Repeat("a", model.MaxTitleLength+1), ErrTituloLargo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newTestService().CrearNota(model.Notes{Title: tt.title})
			if !errors.Is(err, tt.want) {
				t.Errorf("CrearNota = %v, quiero %v", err, tt.want)
			}
		})
	}
}

func TestCrearNotaRecortaEspacios(t *testing.T) {
	nota, err := newTestService().CrearNota(model.Notes{Title: "  con espacios  "})
	if err != nil {
		t.Fatalf("CrearNota: %v", err)
	}

	if nota.Title != "con espacios" {
		t.Errorf("título = %q, quiero %q", nota.Title, "con espacios")
	}
}

func TestCrearNotaPoneLaFecha(t *testing.T) {
	nota, err := newTestService().CrearNota(model.Notes{Title: "con fecha"})
	if err != nil {
		t.Fatalf("CrearNota: %v", err)
	}

	if nota.Fecha.IsZero() {
		t.Error("la nota se creó sin fecha")
	}
}

func TestUpdateNoteValidaIgualQueCrear(t *testing.T) {
	s := newTestService()

	creada, err := s.CrearNota(model.Notes{Title: "original"})
	if err != nil {
		t.Fatalf("CrearNota: %v", err)
	}

	if _, err := s.UpdateNote(creada.ID, model.Notes{Title: ""}); !errors.Is(err, ErrTituloVacio) {
		t.Errorf("UpdateNote con título vacío = %v, quiero ErrTituloVacio", err)
	}
	if _, err := s.UpdateNote(creada.ID, model.Notes{Title: strings.Repeat("a", 200)}); !errors.Is(err, ErrTituloLargo) {
		t.Errorf("UpdateNote con título largo = %v, quiero ErrTituloLargo", err)
	}
}

func TestOperacionesSobreIDInexistente(t *testing.T) {
	s := newTestService()

	if _, err := s.ObtenNotaPorID(404); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("ObtenNotaPorID = %v, quiero ErrNotFound", err)
	}
	if _, err := s.UpdateNote(404, model.Notes{Title: "x"}); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("UpdateNote = %v, quiero ErrNotFound", err)
	}
	if err := s.Delete(404); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Delete = %v, quiero ErrNotFound", err)
	}
}

func TestCicloCompleto(t *testing.T) {
	s := newTestService()

	creada, err := s.CrearNota(model.Notes{Title: "primera", Content: "contenido"})
	if err != nil {
		t.Fatalf("CrearNota: %v", err)
	}

	notas, err := s.ObtenTodasLasNotas()
	if err != nil {
		t.Fatalf("ObtenTodasLasNotas: %v", err)
	}
	if len(notas) != 1 {
		t.Fatalf("hay %d notas, quiero 1", len(notas))
	}

	if _, err := s.UpdateNote(creada.ID, model.Notes{Title: "segunda"}); err != nil {
		t.Fatalf("UpdateNote: %v", err)
	}

	obtenida, err := s.ObtenNotaPorID(creada.ID)
	if err != nil {
		t.Fatalf("ObtenNotaPorID: %v", err)
	}
	if obtenida.Title != "segunda" {
		t.Errorf("título = %q, quiero %q", obtenida.Title, "segunda")
	}

	if err := s.Delete(creada.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	notas, err = s.ObtenTodasLasNotas()
	if err != nil {
		t.Fatalf("ObtenTodasLasNotas: %v", err)
	}
	if len(notas) != 0 {
		t.Errorf("quedan %d notas tras borrar, quiero 0", len(notas))
	}
}
