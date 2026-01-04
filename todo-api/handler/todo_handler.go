package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"todo-api/store"
)

type TodoHandler struct {
	store *store.TodoStore
}

func NewTodoHandler(store *store.TodoStore) *TodoHandler {
	return &TodoHandler{store: store}
}

func (h *TodoHandler) HandleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var body struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		todo := h.store.Create(body.Title)
		json.NewEncoder(w).Encode(todo)

	case http.MethodGet:
		todos := h.store.List()
		json.NewEncoder(w).Encode(todos)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *TodoHandler) HandleTodoByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/todos/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPatch:
		var body struct {
			Completed bool `json:"completed"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		todo, ok := h.store.Update(id, body.Completed)
		if !ok {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(todo)

	case http.MethodDelete:
		if !h.store.Delete(id) {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
