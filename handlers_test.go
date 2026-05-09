package main

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) (*http.ServeMux, *memoryStore) {
	t.Helper()
	templates = template.Must(template.ParseFS(staticFS, "static/*.html"))
	store := newMemoryStore()
	mux := http.NewServeMux()
	registerRoutes(mux, store)
	return mux, store
}

func seed(t *testing.T, s *memoryStore, items ...Todo) {
	t.Helper()
	for _, it := range items {
		if err := s.Add(context.Background(), it); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
}

func mkTodo(id, text string, done bool, offsetSec int) Todo {
	base := time.Date(2026, 5, 9, 12, 0, 0, 0, time.UTC)
	return Todo{ID: id, Text: text, Done: done, CreatedAt: base.Add(time.Duration(offsetSec) * time.Second)}
}

// --- US1: index + add -------------------------------------------------

func TestIndex_EmptyListShowsEmptyHint(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "No todos yet.") {
		t.Errorf("missing empty hint; body=%s", body)
	}
}

func TestIndex_RendersExistingTodosInOrder(t *testing.T) {
	mux, store := newTestServer(t)
	seed(t, store,
		mkTodo("01HZZZ0000000000000000000A", "first", false, 0),
		mkTodo("01HZZZ0000000000000000000B", "second", true, 1),
	)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	if !strings.Contains(body, "first") || !strings.Contains(body, "second") {
		t.Fatalf("missing todos; body=%s", body)
	}
	if strings.Index(body, "first") > strings.Index(body, "second") {
		t.Errorf("ordering wrong: 'first' should appear before 'second'")
	}
	// Done state is reflected via class="done"
	if !strings.Contains(body, `class="done"`) {
		t.Errorf("done todo missing class=done")
	}
}

func TestAddTodo_AppendsAndReturnsListFragment(t *testing.T) {
	mux, store := newTestServer(t)
	rec := httptest.NewRecorder()
	form := url.Values{"text": {"Buy milk"}}
	req := httptest.NewRequest("POST", "/todos", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Buy milk") {
		t.Errorf("response missing new todo; body=%s", body)
	}
	if !strings.Contains(body, "<ul>") {
		t.Errorf("response missing list fragment; body=%s", body)
	}
	got, _ := store.List(context.Background())
	if len(got) != 1 || got[0].Text != "Buy milk" {
		t.Errorf("store contents wrong: %+v", got)
	}
}

func TestAddTodo_RejectsEmptyWith400(t *testing.T) {
	mux, store := newTestServer(t)
	rec := httptest.NewRecorder()
	form := url.Values{"text": {"   "}}
	req := httptest.NewRequest("POST", "/todos", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	mux.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("status=%d want 400; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "empty") {
		t.Errorf("missing empty-error message; body=%s", rec.Body.String())
	}
	got, _ := store.List(context.Background())
	if len(got) != 0 {
		t.Errorf("store should be empty, got %d items", len(got))
	}
}

func TestAddTodo_RejectsOver1024CharsWith400(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	long := strings.Repeat("a", 1025)
	form := url.Values{"text": {long}}
	req := httptest.NewRequest("POST", "/todos", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	mux.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Errorf("status=%d want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "1024") {
		t.Errorf("missing length-limit message; body=%s", rec.Body.String())
	}
}

func TestAddTodo_EscapesHTMLInRenderedFragment(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	form := url.Values{"text": {`<script>alert(1)</script>`}}
	req := httptest.NewRequest("POST", "/todos", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	mux.ServeHTTP(rec, req)
	body := rec.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Errorf("XSS payload not escaped: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Errorf("expected escaped form, got: %s", body)
	}
}

func TestAddTodo_TrimsWhitespace(t *testing.T) {
	mux, store := newTestServer(t)
	rec := httptest.NewRecorder()
	form := url.Values{"text": {"   Hello  "}}
	req := httptest.NewRequest("POST", "/todos", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	mux.ServeHTTP(rec, req)
	got, _ := store.List(context.Background())
	if len(got) != 1 || got[0].Text != "Hello" {
		t.Errorf("expected trimmed 'Hello', got %+v", got)
	}
}

// --- US2: toggle ------------------------------------------------------

func TestToggleTodo_FlipsToDone(t *testing.T) {
	mux, store := newTestServer(t)
	id := "01HZZZ0000000000000000000A"
	seed(t, store, mkTodo(id, "x", false, 0))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/todos/"+id+"/toggle", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
	}
	got, _ := store.Get(context.Background(), id)
	if !got.Done {
		t.Errorf("todo not marked done")
	}
	if !strings.Contains(rec.Body.String(), `class="done"`) {
		t.Errorf("response fragment missing class=done; body=%s", rec.Body.String())
	}
}

func TestToggleTodo_FlipsBackToOpen(t *testing.T) {
	mux, store := newTestServer(t)
	id := "01HZZZ0000000000000000000A"
	seed(t, store, mkTodo(id, "x", true, 0))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/todos/"+id+"/toggle", nil))
	got, _ := store.Get(context.Background(), id)
	if got.Done {
		t.Errorf("todo not flipped back to open")
	}
}

func TestToggleTodo_Returns404OnUnknownID(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/todos/01HZZZ0000000000000000000Z/toggle", nil))
	if rec.Code != 404 {
		t.Errorf("status=%d want 404", rec.Code)
	}
}

func TestToggleTodo_Returns400OnMalformedID(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/todos/not-a-ulid/toggle", nil))
	if rec.Code != 400 {
		t.Errorf("status=%d want 400", rec.Code)
	}
}

func TestToggleTodo_PersistsAcrossListReload(t *testing.T) {
	mux, store := newTestServer(t)
	id := "01HZZZ0000000000000000000A"
	seed(t, store, mkTodo(id, "x", false, 0))
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/todos/"+id+"/toggle", nil))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), `class="done"`) {
		t.Errorf("done state not reflected on reload")
	}
}

// --- US3: delete ------------------------------------------------------

func TestDeleteTodo_RemovesItem(t *testing.T) {
	mux, store := newTestServer(t)
	id := "01HZZZ0000000000000000000A"
	seed(t, store, mkTodo(id, "x", false, 0), mkTodo("01HZZZ0000000000000000000B", "y", false, 1))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("DELETE", "/todos/"+id, nil))
	if rec.Code != 200 {
		t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
	}
	got, _ := store.List(context.Background())
	if len(got) != 1 || got[0].ID == id {
		t.Errorf("delete failed: %+v", got)
	}
}

func TestDeleteTodo_Returns404OnUnknownID(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("DELETE", "/todos/01HZZZ0000000000000000000Z", nil))
	if rec.Code != 404 {
		t.Errorf("status=%d want 404", rec.Code)
	}
}

func TestDeleteTodo_Returns400OnMalformedID(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("DELETE", "/todos/bad", nil))
	if rec.Code != 400 {
		t.Errorf("status=%d want 400", rec.Code)
	}
}

func TestDeleteTodo_LastItemTriggersEmptyStateOOB(t *testing.T) {
	mux, store := newTestServer(t)
	id := "01HZZZ0000000000000000000A"
	seed(t, store, mkTodo(id, "x", false, 0))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("DELETE", "/todos/"+id, nil))
	body := rec.Body.String()
	if !strings.Contains(body, `hx-swap-oob`) || !strings.Contains(body, "No todos yet.") {
		t.Errorf("expected OOB empty-state fragment; body=%s", body)
	}
}

// --- Polish -----------------------------------------------------------

func TestHealthz(t *testing.T) {
	mux, _ := newTestServer(t)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Body.String() != "ok\n" {
		t.Errorf("body=%q want ok\\n", rec.Body.String())
	}
}
