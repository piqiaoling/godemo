package main

import (
	"log/slog"
	"net/http"
	"os"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		slog.Error("配置错误", "err", err)
		os.Exit(1)
	}
	logger := NewLogger(os.Stdout)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		logger.InfoContext(r.Context(), "handling ping")
		_, _ = w.Write([]byte("pong"))
	})
	_ = http.ListenAndServe(cfg.Addr, requestIDMiddleware(logger, mux))
}
