// Package model define las entidades del dominio.
package model

import "time"

// MaxTitleLength es el máximo de caracteres del título que acepta la API.
const MaxTitleLength = 120

// Notes es una nota. ID y Fecha los asigna el servidor: si vinieran del

type Notes struct {
	ID      int       `json:"id"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
	Fecha   time.Time `json:"fecha"`
}
