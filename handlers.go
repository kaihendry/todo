package main

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

const maxTodoLen = 1024

var ulidRe = regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)

func indexHandler(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		todos, err := store.List(r.Context())
		if err != nil {
			slog.Error("list todos", "error", err)
			http.Error(w, "Could not load todos. Try again.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := templates.ExecuteTemplate(w, "index.html", todos); err != nil {
			slog.Error("render index", "error", err)
		}
	}
}

func addTodoHandler(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			renderError(w, http.StatusBadRequest, "Invalid form submission.")
			return
		}
		text := strings.TrimSpace(r.FormValue("text"))
		if text == "" {
			renderError(w, http.StatusBadRequest, "Cannot add an empty todo.")
			return
		}
		if len(text) > maxTodoLen {
			renderError(w, http.StatusBadRequest, "Todo too long (max 1024 chars).")
			return
		}
		now := time.Now().UTC().Truncate(time.Millisecond)
		id := ulid.MustNew(ulid.Timestamp(now), ulid.DefaultEntropy()).String()
		todo := Todo{ID: id, Text: text, Done: false, CreatedAt: now}
		if err := store.Add(r.Context(), todo); err != nil {
			slog.Error("add todo", "error", err, "todo_id", id)
			renderError(w, http.StatusInternalServerError, "Could not save todo. Try again.")
			return
		}
		slog.Info("todo added", "todo_id", id)
		todos, err := store.List(r.Context())
		if err != nil {
			slog.Error("list after add", "error", err)
			renderError(w, http.StatusInternalServerError, "Saved, but could not refresh list.")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := templates.ExecuteTemplate(w, "_list.html", todos); err != nil {
			slog.Error("render list fragment", "error", err)
		}
		// clear the inline error slot via OOB swap
		_, _ = w.Write([]byte(`<div id="add-error" hx-swap-oob="outerHTML"></div>`))
	}
}

func toggleTodoHandler(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !ulidRe.MatchString(id) {
			http.Error(w, "Bad id", http.StatusBadRequest)
			return
		}
		current, err := store.Get(r.Context(), id)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.Error(w, "This todo no longer exists. Reload.", http.StatusNotFound)
				return
			}
			slog.Error("get todo", "error", err, "todo_id", id)
			http.Error(w, "Could not load todo.", http.StatusInternalServerError)
			return
		}
		updated := current
		updated.Done = !current.Done
		if err := store.Toggle(r.Context(), id, updated.Done); err != nil {
			if errors.Is(err, ErrNotFound) {
				http.Error(w, "This todo no longer exists. Reload.", http.StatusNotFound)
				return
			}
			slog.Error("toggle todo", "error", err, "todo_id", id)
			http.Error(w, "Could not toggle todo.", http.StatusInternalServerError)
			return
		}
		slog.Info("todo toggled", "todo_id", id, "done", updated.Done)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := templates.ExecuteTemplate(w, "_item.html", updated); err != nil {
			slog.Error("render item fragment", "error", err)
		}
	}
}

func deleteTodoHandler(store Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !ulidRe.MatchString(id) {
			http.Error(w, "Bad id", http.StatusBadRequest)
			return
		}
		if err := store.Delete(r.Context(), id); err != nil {
			if errors.Is(err, ErrNotFound) {
				http.Error(w, "This todo no longer exists.", http.StatusNotFound)
				return
			}
			slog.Error("delete todo", "error", err, "todo_id", id)
			http.Error(w, "Could not delete todo.", http.StatusInternalServerError)
			return
		}
		slog.Info("todo deleted", "todo_id", id)
		todos, err := store.List(r.Context())
		if err != nil {
			slog.Error("list after delete", "error", err)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if len(todos) == 0 {
			if err := templates.ExecuteTemplate(w, "_empty_oob.html", nil); err != nil {
				slog.Error("render empty oob", "error", err)
			}
		}
	}
}

func healthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	}
}

func renderError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := templates.ExecuteTemplate(w, "_error.html", msg); err != nil {
		slog.Error("render error fragment", "error", err)
	}
}
