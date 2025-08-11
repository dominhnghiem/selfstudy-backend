package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dominhnghiem/selfstudy-project/backend/internal/app"
)

func main() {
	srv := app.NewServer()
	go func() { _ = srv.Start() }()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
