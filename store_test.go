package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func runStoreContract(t *testing.T, factory func(t *testing.T) Store) {
	t.Helper()

	t.Run("Add then List returns items in CreatedAt order", func(t *testing.T) {
		s := factory(t)
		ctx := context.Background()
		base := time.Now().UTC().Truncate(time.Millisecond)
		todos := []Todo{
			{ID: "01HZZZ0000000000000000000B", Text: "first", CreatedAt: base},
			{ID: "01HZZZ0000000000000000000C", Text: "second", CreatedAt: base.Add(1 * time.Second)},
			{ID: "01HZZZ0000000000000000000A", Text: "third", CreatedAt: base.Add(2 * time.Second)},
		}
		for _, td := range todos {
			if err := s.Add(ctx, td); err != nil {
				t.Fatalf("Add: %v", err)
			}
		}
		got, err := s.List(ctx)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("len=%d, want 3", len(got))
		}
		want := []string{"first", "second", "third"}
		for i, g := range got {
			if g.Text != want[i] {
				t.Errorf("List[%d].Text=%q want %q", i, g.Text, want[i])
			}
		}
	})

	t.Run("Get returns added todo", func(t *testing.T) {
		s := factory(t)
		ctx := context.Background()
		td := Todo{ID: "01HZZZ0000000000000000000B", Text: "hi", CreatedAt: time.Now().UTC().Truncate(time.Millisecond)}
		if err := s.Add(ctx, td); err != nil {
			t.Fatalf("Add: %v", err)
		}
		got, err := s.Get(ctx, td.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if got.Text != "hi" || got.Done != false {
			t.Errorf("got %+v want text=hi done=false", got)
		}
	})

	t.Run("Get unknown returns ErrNotFound", func(t *testing.T) {
		s := factory(t)
		_, err := s.Get(context.Background(), "01HZZZ0000000000000000000Z")
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("err=%v want ErrNotFound", err)
		}
	})

	t.Run("Toggle flips done state", func(t *testing.T) {
		s := factory(t)
		ctx := context.Background()
		td := Todo{ID: "01HZZZ0000000000000000000B", Text: "x", CreatedAt: time.Now().UTC().Truncate(time.Millisecond)}
		if err := s.Add(ctx, td); err != nil {
			t.Fatalf("Add: %v", err)
		}
		if err := s.Toggle(ctx, td.ID, true); err != nil {
			t.Fatalf("Toggle to true: %v", err)
		}
		got, _ := s.Get(ctx, td.ID)
		if !got.Done {
			t.Error("Done=false after Toggle(true)")
		}
		if err := s.Toggle(ctx, td.ID, false); err != nil {
			t.Fatalf("Toggle to false: %v", err)
		}
		got, _ = s.Get(ctx, td.ID)
		if got.Done {
			t.Error("Done=true after Toggle(false)")
		}
	})

	t.Run("Toggle unknown returns ErrNotFound", func(t *testing.T) {
		s := factory(t)
		err := s.Toggle(context.Background(), "01HZZZ0000000000000000000Z", true)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("err=%v want ErrNotFound", err)
		}
	})

	t.Run("Delete removes todo", func(t *testing.T) {
		s := factory(t)
		ctx := context.Background()
		td := Todo{ID: "01HZZZ0000000000000000000B", Text: "x", CreatedAt: time.Now().UTC().Truncate(time.Millisecond)}
		if err := s.Add(ctx, td); err != nil {
			t.Fatalf("Add: %v", err)
		}
		if err := s.Delete(ctx, td.ID); err != nil {
			t.Fatalf("Delete: %v", err)
		}
		_, err := s.Get(ctx, td.ID)
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("Get after Delete: err=%v want ErrNotFound", err)
		}
	})

	t.Run("Delete unknown returns ErrNotFound", func(t *testing.T) {
		s := factory(t)
		err := s.Delete(context.Background(), "01HZZZ0000000000000000000Z")
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("err=%v want ErrNotFound", err)
		}
	})
}

func TestMemoryStoreContract(t *testing.T) {
	runStoreContract(t, func(t *testing.T) Store { return newMemoryStore() })
}
