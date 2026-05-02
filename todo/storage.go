package todo

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
)

var (
	ErrNotFound    = errors.New("Task not found")
	ErrInvalidTask = errors.New("Task title must not be empty")
	ErrDuplicateID = errors.New("Task ID already exists")
)

type Storage struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Todo
}

func NewStorage() *Storage {
	return &Storage{
		nextID: 1,
		items:  make(map[int]Todo),
	}
}

func validate(todo Todo) error {
	if strings.TrimSpace(todo.Title) == "" {
		return ErrInvalidTask
	}
	return nil
}

func (storage *Storage) Create(ctx context.Context, todo Todo) (Todo, error) {
	if err := ctx.Err(); err != nil {
		return Todo{}, err
	}
	if err := validate(todo); err != nil {
		return Todo{}, err
	}

	storage.mu.Lock()
	defer storage.mu.Unlock()

	if todo.ID > 0 {
		if _, exists := storage.items[todo.ID]; exists {
			return Todo{}, ErrDuplicateID
		}
		if todo.ID >= storage.nextID {
			storage.nextID = todo.ID + 1
		}
	} else {
		todo.ID = storage.nextID
		storage.nextID++
	}

	storage.items[todo.ID] = todo
	return todo, nil
}

func (storage *Storage) List(ctx context.Context) ([]Todo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	storage.mu.RLock()
	defer storage.mu.RUnlock()

	list := make([]Todo, 0, len(storage.items))
	for _, item := range storage.items {
		list = append(list, item)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})

	return list, nil
}

func (storage *Storage) Update(ctx context.Context, id int, todo Todo) (Todo, error) {
	if err := ctx.Err(); err != nil {
		return Todo{}, err
	}
	if err := validate(todo); err != nil {
		return Todo{}, err
	}

	storage.mu.Lock()
	defer storage.mu.Unlock()

	if _, exists := storage.items[id]; !exists {
		return Todo{}, ErrNotFound
	}

	todo.ID = id
	storage.items[id] = todo
	return todo, nil
}

func (storage *Storage) Delete(ctx context.Context, id int) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	storage.mu.Lock()
	defer storage.mu.Unlock()

	if _, exists := storage.items[id]; !exists {
		return ErrNotFound
	}

	delete(storage.items, id)
	return nil
}

func (storage *Storage) Get(ctx context.Context, id int) (Todo, error) {
	if err := ctx.Err(); err != nil {
		return Todo{}, err
	}

	storage.mu.RLock()
	defer storage.mu.RUnlock()

	item, exists := storage.items[id]

	if !exists {
		return Todo{}, ErrNotFound
	}
	return item, nil
}
