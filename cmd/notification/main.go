package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"notification-platform/internal/infrastructure/observability"

	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	notificationhttp "notification-platform/internal/transport/http"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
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

	mux.HandleFunc("POST /notifications/payment-status", notificationhttp.PaymentStatusHandler)

	handler := otelhttp.NewHandler(mux, "notification-platform")

	log.Println("notification-platform started on :18081")

	if err := http.ListenAndServe(":18081", handler); err != nil {
		log.Fatal(err)
	}
}
