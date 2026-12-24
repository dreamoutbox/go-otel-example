// Service A: public entry point. GET /hello calls service B and returns its reply.
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/dreamoutbox/go-otel-example/internal/telemetry"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	shutdown, err := telemetry.Setup(ctx, "service-a")
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(context.Background())

	serviceBURL := os.Getenv("SERVICE_B_URL")
	// otelhttp.NewTransport injects the traceparent header into outgoing calls.
	client := &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport), Timeout: 5 * time.Second}
	tracer := otel.Tracer("service-a")

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), "build-greeting")
		defer span.End()

		name := r.URL.Query().Get("name")
		if name == "" {
			name = "world"
		}
		span.SetAttributes(attribute.String("greeting.name", name))
		slog.InfoContext(ctx, "handling greeting request", "name", name)

		targetURL := serviceBURL + "/work?name=" + name
		if r.URL.Query().Get("fail") == "true" {
			targetURL += "&fail=true"
		}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		resp, err := client.Do(req)
		if err != nil {
			span.RecordError(err)
			slog.ErrorContext(ctx, "service-b call failed", "err", err)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= http.StatusInternalServerError {
			slog.ErrorContext(ctx, "service-b returned error", "status", resp.StatusCode)
			http.Error(w, string(body), http.StatusBadGateway)
			return
		}
		fmt.Fprintf(w, "service-a -> %s", body)
	})

	// otelhttp.NewHandler creates a server span and records request metrics.
	server := &http.Server{Addr: ":8080", Handler: otelhttp.NewHandler(mux, "service-a")}
	go func() {
		<-ctx.Done()
		server.Shutdown(context.Background())
	}()
	log.Println("service-a listening on :8080")
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
