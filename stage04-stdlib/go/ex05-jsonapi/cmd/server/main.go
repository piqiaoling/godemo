package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"godemo/stage04-stdlib/go/ex05-jsonapi/internal/handler"
	"godemo/stage04-stdlib/go/ex05-jsonapi/internal/repository"
	"godemo/stage04-stdlib/go/ex05-jsonapi/internal/service"
)

func main() {
	svc := service.NewTodoService(repository.NewMemoryRepo())
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           handler.New(svc).Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
