// Package handlers demonstrates manual child spans inside automatic HTTP spans.
package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func NewMux(provider trace.TracerProvider) http.Handler {
	mux := http.NewServeMux()
	route := func(path string, h http.HandlerFunc) {
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Trace-ID", trace.SpanContextFromContext(r.Context()).TraceID().String())
			h(w, r)
		})
		mux.Handle("GET "+path, otelhttp.NewHandler(handler, "GET "+path, otelhttp.WithRouteTracking(),
			otelhttp.WithTracerProvider(provider), otelhttp.WithPropagators(propagation.TraceContext{}),
			otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string { return r.Method + " " + path }),
		))
	}
	route("/ping", PingHandler)
	route("/hello", HelloHandler)
	route("/orders", OrdersHandler)
	return mux
}

func PingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "pong")
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "Hello, %s!", name)
}

var errInventory = errors.New("simulated inventory outage")

// OrdersHandler simulates a read. No orders are created or stored.
func OrdersHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tracer := trace.SpanFromContext(ctx).TracerProvider().Tracer("otel-starter/orders")
	mode := r.URL.Query().Get("mode")
	delay := 20 * time.Millisecond
	if mode == "slow" {
		delay = 350 * time.Millisecond
	} else if mode != "" && mode != "error" {
		http.Error(w, "mode must be slow or error", http.StatusBadRequest)
		return
	}
	if err := step(ctx, tracer, "inventory.lookup", delay, mode == "error"); err != nil {
		if errors.Is(err, errInventory) {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
		}
		return
	}
	if err := step(ctx, tracer, "pricing.quote", 10*time.Millisecond, false); err != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"items":2,"currency":"IDR","total":75000}`)
}

func step(ctx context.Context, tracer trace.Tracer, name string, delay time.Duration, fail bool) error {
	ctx, span := tracer.Start(ctx, name)
	defer span.End()
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}
	if fail {
		span.RecordError(errInventory)
		span.SetStatus(codes.Error, errInventory.Error())
		return errInventory
	}
	return nil
}
