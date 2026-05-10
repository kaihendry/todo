package main

import (
	"context"
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

//go:embed all:static
var staticFS embed.FS

var templates *template.Template

func main() {
	setupLogging()

	store, err := buildStore(context.Background())
	if err != nil {
		slog.Error("build store", "error", err)
		os.Exit(1)
	}

	templates = template.Must(template.ParseFS(staticFS, "static/*.html"))

	mux := http.NewServeMux()
	registerRoutes(mux, store)

	wrapped := requestLogger(mux)

	if _, isLambda := os.LookupEnv("AWS_LAMBDA_FUNCTION_NAME"); isLambda {
		adapter := httpadapter.NewV2(wrapped)
		lambda.Start(adapter.ProxyWithContext)
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	slog.Info("listening", "port", port)
	if err := http.ListenAndServe(":"+port, wrapped); err != nil {
		slog.Error("http listen", "error", err)
		os.Exit(1)
	}
}

func buildStore(ctx context.Context) (Store, error) {
	if table := os.Getenv("TODO_TABLE"); table != "" {
		slog.Info("using DynamoDB store", "table", table)
		return newDynamoStore(ctx, table)
	}
	slog.Info("using in-memory store (TODO_TABLE not set)")
	return newMemoryStore(), nil
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(ww, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func staticAsset(path, contentType string) http.HandlerFunc {
	body, err := staticFS.ReadFile(path)
	if err != nil {
		panic("missing embedded asset: " + path)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(body)
	}
}

func registerRoutes(mux *http.ServeMux, store Store) {
	mux.Handle("GET /{$}", indexHandler(store))
	mux.Handle("POST /todos", addTodoHandler(store))
	mux.Handle("POST /todos/{id}/toggle", toggleTodoHandler(store))
	mux.Handle("DELETE /todos/{id}", deleteTodoHandler(store))
	mux.Handle("GET /healthz", healthHandler())
	mux.HandleFunc("GET /style.css", staticAsset("static/style.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /htmx.min.js", staticAsset("static/htmx.min.js", "application/javascript; charset=utf-8"))
}
