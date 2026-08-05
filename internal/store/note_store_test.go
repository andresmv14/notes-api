package store

import (
	"errors"
	"sync"
	"testing"

	"notes-in-memory/internal/model"
)

func TestCreateAsignaIDsUnicos(t *testing.T) {
	s := New()

	vistos := make(map[int]bool)
	for i := 0; i < 100; i++ {
		nota, err := s.Create(&model.Notes{Title: "titulo"})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if nota.ID == 0 {
			t.Fatal("Create devolvió una nota con ID 0")
		}
		if vistos[nota.ID] {
			t.Fatalf("ID %d repetido", nota.ID)
		}
		vistos[nota.ID] = true
	}
}

func TestCreateIgnoraElIDDelCliente(t *testing.T) {
	s := New()

	nota, err := s.Create(&model.Notes{ID: 999, Title: "titulo"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if nota.ID == 999 {
		t.Error("el store aceptó el ID que venía en la nota")
	}
}

func TestCreateNil(t *testing.T) {
	if _, err := New().Create(nil); !errors.Is(err, ErrNilNote) {
		t.Errorf("Create(nil) = %v, quiero ErrNilNote", err)
	}
}

func TestGetByIdInexistente(t *testing.T) {
	if _, err := New().GetById(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetById = %v, quiero ErrNotFound", err)
	}
}

func TestGetAllOrdenadoPorID(t *testing.T) {
	s := New()

	for _, titulo := range []string{"a", "b", "c", "d"} {
		if _, err := s.Create(&model.Notes{Title: titulo}); err != nil {
			t.Fatalf("Create: %v", err)
		}
	}

	notas, err := s.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(notas) != 4 {
		t.Fatalf("GetAll devolvió %d notas, quiero 4", len(notas))
	}

	for i := 1; i < len(notas); i++ {
		if notas[i-1].ID >= notas[i].ID {
			t.Fatalf("notas desordenadas: %d antes que %d", notas[i-1].ID, notas[i].ID)
		}
	}
}

func TestGetAllDevuelveCopias(t *testing.T) {
	s := New()

	if _, err := s.Create(&model.Notes{Title: "original"}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	notas, err := s.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	notas[0].Title = "modificada por fuera"

	guardada, err := s.GetById(notas[0].ID)
	if err != nil {
		t.Fatalf("GetById: %v", err)
	}
	if guardada.Title != "original" {
		t.Errorf("el store devolvió una referencia mutable: título = %q", guardada.Title)
	}
}

func TestUpdate(t *testing.T) {
	s := New()

	creada, err := s.Create(&model.Notes{Title: "antes", Content: "x"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	actualizada, err := s.Update(creada.ID, &model.Notes{ID: 777, Title: "después", Content: "y"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	if actualizada.ID != creada.ID {
		t.Errorf("ID = %d, quiero %d", actualizada.ID, creada.ID)
	}
	if actualizada.Title != "después" || actualizada.Content != "y" {
		t.Errorf("la nota no se actualizó: %+v", actualizada)
	}
	if !actualizada.Fecha.Equal(creada.Fecha) {
		t.Errorf("Update cambió la fecha de creación: %v -> %v", creada.Fecha, actualizada.Fecha)
	}
}

func TestUpdateInexistente(t *testing.T) {
	if _, err := New().Update(1, &model.Notes{Title: "x"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update = %v, quiero ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	s := New()

	creada, err := s.Create(&model.Notes{Title: "adios"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := s.Delete(creada.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.GetById(creada.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("la nota sigue ahí tras Delete: %v", err)
	}
	if err := s.Delete(creada.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("segundo Delete = %v, quiero ErrNotFound", err)
	}
}

// TestAccesoConcurrente golpea el store desde muchas goroutines a la vez. Sin

func TestAccesoConcurrente(t *testing.T) {
	s := New()

	const goroutines = 50
	const porGoroutine = 20

	var wg sync.WaitGroup
	ids := make(chan int, goroutines*porGoroutine)

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < porGoroutine; i++ {
				nota, err := s.Create(&model.Notes{Title: "concurrente"})
				if err != nil {
					t.Errorf("Create: %v", err)
					return
				}
				ids <- nota.ID

				if _, err := s.GetById(nota.ID); err != nil {
					t.Errorf("GetById(%d): %v", nota.ID, err)
					return
				}
				if _, err := s.Update(nota.ID, &model.Notes{Title: "actualizada"}); err != nil {
					t.Errorf("Update(%d): %v", nota.ID, err)
					return
				}
				if _, err := s.GetAll(); err != nil {
					t.Errorf("GetAll: %v", err)
					return
				}
			}
		}()
	}

	wg.Wait()
	close(ids)

	vistos := make(map[int]bool, goroutines*porGoroutine)
	for id := range ids {
		if vistos[id] {
			t.Fatalf("el ID %d se entregó a dos peticiones", id)
		}
		vistos[id] = true
	}

	notas, err := s.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(notas) != goroutines*porGoroutine {
		t.Errorf("hay %d notas, quiero %d", len(notas), goroutines*porGoroutine)
	}
}
