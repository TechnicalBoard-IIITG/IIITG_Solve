package platform

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

// Wait keeps the service alive until Compose requests shutdown.
func Wait(name string) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Printf("%s ready", name)
	<-ctx.Done()
}
