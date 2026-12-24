package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"godemo/stage08-capstone/go/taskflow/internal/config"
	"godemo/stage08-capstone/go/taskflow/internal/events"
	"godemo/stage08-capstone/go/taskflow/internal/handler"
	"godemo/stage08-capstone/go/taskflow/internal/repository"
	"godemo/stage08-capstone/go/taskflow/internal/service"
)

func main() {
	cfg := config.Load()
	repo, err := repository.Open(cfg.DBDSN)
	if err != nil {
		panic(err)
	}
	defer repo.Close()

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	bus := events.NewBus(rootCtx, 64, func(ctx context.Context, e events.Event) {
		msg := fmt.Sprintf("任务 %d (%s) 已完成", e.TaskID, e.Title)
		if err := repo.CreateNotification(ctx, e.UserID, e.TaskID, msg); err != nil {
			slog.Error("create notification failed", "err", err)
		}
	})
	defer bus.Close()

	svc := service.New(repo, bus, cfg.JWTSecret)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler.NewRouter(svc, cfg.JWTSecret),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		slog.Info("taskflow listening", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed", "err", err)
			stop()
		}
	}()
	<-rootCtx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
