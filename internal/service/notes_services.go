// Package service contiene la lógica de negocio de las notas: validación y

package service

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"notes-in-memory/internal/model"
	"notes-in-memory/internal/store"
)

var (
	// ErrTituloVacio y ErrTituloLargo son de entrada del usuario: el handler

	ErrTituloVacio = errors.New("el título es obligatorio")
	ErrTituloLargo = fmt.Errorf("el título no puede superar los %d caracteres", model.MaxTitleLength)
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{
		store: s,
	}
}

func (s *Service) ObtenTodasLasNotas() ([]*model.Notes, error) {
	notes, err := s.store.GetAll()
	if err != nil {
		return nil, err
	}
	return notes, nil
}

func (s *Service) ObtenNotaPorID(id int) (*model.Notes, error) {
	return s.store.GetById(id)
}

// CrearNota valida la nota y le pone la fecha del servidor.
func (s *Service) CrearNota(note model.Notes) (*model.Notes, error) {
	if err := normaliza(&note); err != nil {
		return nil, err
	}

	note.Fecha = time.Now().UTC()

	return s.store.Create(&note)
}

// UpdateNote reemplaza el contenido de una nota existente. La fecha original

func (s *Service) UpdateNote(id int, note model.Notes) (*model.Notes, error) {
	if err := normaliza(&note); err != nil {
		return nil, err
	}

	return s.store.Update(id, &note)
}

func (s *Service) Delete(id int) error {
	return s.store.Delete(id)
}

func normaliza(note *model.Notes) error {
	note.Title = strings.TrimSpace(note.Title)

	if note.Title == "" {
		return ErrTituloVacio
	}
	if utf8.RuneCountInString(note.Title) > model.MaxTitleLength {
		return ErrTituloLargo
	}

	return nil
}
