package main

import (
	"context"
	"errors"
	"time"
)

type Todo struct {
	ID        string
	Text      string
	Done      bool
	CreatedAt time.Time
}

type Store interface {
	List(ctx context.Context) ([]Todo, error)
	Get(ctx context.Context, id string) (Todo, error)
	Add(ctx context.Context, t Todo) error
	Toggle(ctx context.Context, id string, done bool) error
	Delete(ctx context.Context, id string) error
}

var ErrNotFound = errors.New("todo not found")
