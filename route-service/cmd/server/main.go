package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"route-service/internal/auth"
	"route-service/internal/httpapi"
	"route-service/internal/routing"
	"route-service/internal/service"
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 16 {
		log.Fatal("JWT_SECRET es obligatorio (mínimo 16 caracteres) y debe ser el mismo del servicio de endosos")
	}

	svc := service.NewRouteService(routing.NewDijkstra())
	handler := httpapi.New(svc, auth.NewVerifier(secret), getenv("ALLOWED_ORIGIN", "*"))

	srv := &http.Server{
		Addr:              ":" + getenv("PORT", "8080"), // Cloud Run define PORT
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
	}

	go func() {
		log.Printf("route-service escuchando en %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
