package main

import (
	"log"
	"net/http"

	"todo-api/handler"
	"todo-api/store"
)

func main() {
	todoStore := store.NewTodoStore()
	handler := handler.NewTodoHandler(todoStore)

	mux := http.NewServeMux()
	mux.HandleFunc("/todos", handler.HandleTodos)
	mux.HandleFunc("/todos/", handler.HandleTodoByID)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
