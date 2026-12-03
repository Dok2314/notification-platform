package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/Dok2314/notification-platform/internal/infrastructure/observability"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("load .env: ", err)
	}

	ctx := context.Background()

	shutdown, err := observability.InitTracer(ctx)
	if err != nil {
		log.Fatal("init tracer: ", err)
	}
	defer func() {
		if err := shutdown(context.Background()); err != nil {
			log.Println("shutdown tracer: ", err)
		}
	}()

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	handler := otelhttp.NewHandler(mux, "notification-platform")

	log.Println("notification-platform started on :8081")

	if err := http.ListenAndServe(":8081", handler); err != nil {
		log.Fatal(err)
	}
}
