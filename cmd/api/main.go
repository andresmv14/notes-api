// Command api levanta la API REST de notas en memoria.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notes-in-memory/internal/service"
	"notes-in-memory/internal/store"
	"notes-in-memory/internal/transport"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("[notes] ")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	noteStore := store.New()
	noteService := service.New(noteStore)
	noteHandler := transport.New(noteService)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: noteHandler.Routes(),

		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("servidor escuchando en http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("error al iniciar el servidor: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("apagando servidor...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("apagado forzado: %v", err)
	}
	log.Println("servidor detenido")
}
