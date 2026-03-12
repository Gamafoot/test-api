package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"suscord/internal/app"
	"syscall"
	"time"
)

func main() {
	time.Sleep(3 * time.Second)

	a, err := app.NewApp()
	if err != nil {
		log.Fatalf("init new app error: %+v\n", err)
	}

	go func() {
		if err = a.RunApi(); err != nil {
			log.Fatalf("error run api: %+v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a.Shutdown(ctx)
}
