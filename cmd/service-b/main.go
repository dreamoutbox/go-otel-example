// Service B: does "work" (random delay, occasional error) for service A.
package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/dreamoutbox/go-otel-example/internal/telemetry"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	shutdown, err := telemetry.Setup(ctx, "service-b")
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(context.Background())

	tracer := otel.Tracer("service-b")
	// Custom business metric, exported to Prometheus as work_jobs_total.
	jobsCounter, err := otel.Meter("service-b").Int64Counter("work.jobs",
		metric.WithDescription("Number of jobs processed"))
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		// r.Context() already carries the span context extracted from service A.
		ctx, span := tracer.Start(r.Context(), "do-work")
		defer span.End()

		delay := time.Duration(50+rand.Intn(200)) * time.Millisecond
		time.Sleep(delay)
		jobsCounter.Add(ctx, 1)

		forcedFail := r.URL.Query().Get("fail") == "true"
		if forcedFail || rand.Intn(10) == 0 {
			reason := "random failure"
			if forcedFail {
				reason = "forced failure"
			}
			err := fmt.Errorf("%s", reason)
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			slog.ErrorContext(ctx, "work failed", "delay_ms", delay.Milliseconds(), "err", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		slog.InfoContext(ctx, "work completed", "name", r.URL.Query().Get("name"), "delay_ms", delay.Milliseconds())
		fmt.Fprintf(w, "service-b: hello %s", r.URL.Query().Get("name"))
	})

	server := &http.Server{Addr: ":8081", Handler: otelhttp.NewHandler(mux, "service-b")}
	go func() {
		<-ctx.Done()
		server.Shutdown(context.Background())
	}()
	log.Println("service-b listening on :8081")
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
