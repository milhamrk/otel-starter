package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.opentelemetry.io/otel/codes"
	sdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		path, body string
		status     int
	}{
		{"/ping", "pong", 200}, {"/hello", "Hello, World!", 200},
		{"/hello?name=Ilham", "Hello, Ilham!", 200},
		{"/orders?mode=oops", "mode must be slow or error\n", 400},
		{"/unknown", "404 page not found\n", 404},
	} {
		t.Run(tc.path, func(t *testing.T) {
			tp := sdk.NewTracerProvider()
			defer tp.Shutdown(context.Background())
			w := httptest.NewRecorder()
			NewMux(tp).ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != tc.status || w.Body.String() != tc.body {
				t.Fatalf("got %d %q", w.Code, w.Body)
			}
		})
	}
}

func TestOrderTrace(t *testing.T) {
	const id = "1234567890abcdef1234567890abcdef"
	for _, tc := range []struct {
		query         string
		status, count int
	}{
		{"", 200, 3}, {"?mode=slow", 200, 3}, {"?mode=error", 503, 2},
	} {
		t.Run("orders"+tc.query, func(t *testing.T) {
			rec := tracetest.NewSpanRecorder()
			tp := sdk.NewTracerProvider(sdk.WithSpanProcessor(rec))
			defer tp.Shutdown(context.Background())
			r := httptest.NewRequest(http.MethodGet, "/orders"+tc.query, nil)
			r.Header.Set("traceparent", "00-"+id+"-1111111111111111-01")
			w := httptest.NewRecorder()
			NewMux(tp).ServeHTTP(w, r)
			spans := rec.Ended()
			if w.Code != tc.status || w.Header().Get("X-Trace-ID") != id || len(spans) != tc.count {
				t.Fatalf("status=%d header=%v spans=%d", w.Code, w.Header(), len(spans))
			}
			server := spans[len(spans)-1]
			if !server.Parent().IsRemote() || server.SpanKind() != trace.SpanKindServer || server.Name() != "GET /orders" {
				t.Fatalf("unexpected root %s parent=%v", server.Name(), server.Parent())
			}
			for i, child := range spans[:len(spans)-1] {
				if child.Name() != []string{"inventory.lookup", "pricing.quote"}[i] || child.Parent().SpanID() != server.SpanContext().SpanID() || child.SpanContext().TraceID().String() != id {
					t.Fatalf("wrong child %s / %s", child.Name(), child.Parent().SpanID())
				}
			}
			if tc.status == 503 && (spans[0].Status().Code != codes.Error || len(spans[0].Events()) == 0 || server.Status().Code != codes.Error) {
				t.Fatal("missing error status or exception event")
			}
		})
	}
}
