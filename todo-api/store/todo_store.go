package store

import (
	"sync"
	"time"

	"todo-api/model"
)

type TodoStore struct {
	mu    sync.Mutex
	todos map[int]model.Todo
	nextID int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make(map[int]model.Todo),
		nextID: 1,
	}
}

func (s *TodoStore) Create(title string) model.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo := model.Todo{
		ID:        s.nextID,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}

	s.todos[s.nextID] = todo
	s.nextID++
	return todo
}

func (s *TodoStore) List() []model.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]model.Todo, 0, len(s.todos))
	for _, todo := range s.todos {
		result = append(result, todo)
	}
	return result
}

func (s *TodoStore) Update(id int, completed bool) (model.Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, ok := s.todos[id]
	if !ok {
		return model.Todo{}, false
	}

	todo.Completed = completed
	s.todos[id] = todo
	return todo, true
}

func (s *TodoStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.todos[id]; !ok {
		return false
	}
	delete(s.todos, id)
	return true
}
