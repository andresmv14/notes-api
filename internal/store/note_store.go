// Package store guarda las notas en memoria. Al apagar el proceso se pierden:

package store

import (
	"errors"
	"sort"
	"sync"

	"notes-in-memory/internal/model"
)

var (
	// ErrNotFound lo devuelven las operaciones sobre un ID que no existe. Es un

	ErrNotFound = errors.New("nota no encontrada")

	// ErrNilNote señala un uso incorrecto desde el código, no una petición mal

	ErrNilNote = errors.New("la nota no puede ser nula")
)

type Store interface {
	GetAll() ([]*model.Notes, error)
	GetById(id int) (*model.Notes, error)
	Create(note *model.Notes) (*model.Notes, error)
	Update(id int, note *model.Notes) (*model.Notes, error)
	Delete(id int) error
}

type store struct {
	mu     sync.RWMutex
	notes  map[int]model.Notes
	nextID int
}

// New crea un almacén vacío. El map no se recibe desde fuera a propósito:

func New() Store {
	return &store{
		notes:  make(map[int]model.Notes),
		nextID: 1,
	}
}

func (s *store) GetAll() ([]*model.Notes, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	allNotes := make([]*model.Notes, 0, len(s.notes))
	for _, note := range s.notes {
		copia := note
		allNotes = append(allNotes, &copia)
	}

	sort.Slice(allNotes, func(i, j int) bool { return allNotes[i].ID < allNotes[j].ID })

	return allNotes, nil
}

func (s *store) GetById(id int) (*model.Notes, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	note, exist := s.notes[id]
	if !exist {
		return nil, ErrNotFound
	}

	return &note, nil
}

func (s *store) Create(note *model.Notes) (*model.Notes, error) {
	if note == nil {
		return nil, ErrNilNote
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	nueva := *note
	nueva.ID = s.nextID
	s.nextID++
	s.notes[nueva.ID] = nueva

	return &nueva, nil
}

func (s *store) Update(id int, note *model.Notes) (*model.Notes, error) {
	if note == nil {
		return nil, ErrNilNote
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	actual, exist := s.notes[id]
	if !exist {
		return nil, ErrNotFound
	}

	actualizada := *note
	actualizada.ID = id

	actualizada.Fecha = actual.Fecha
	s.notes[id] = actualizada

	return &actualizada, nil
}

func (s *store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exist := s.notes[id]; !exist {
		return ErrNotFound
	}

	delete(s.notes, id)
	return nil
}
