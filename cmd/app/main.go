package main

import (
	"log"
	"net/http"

	"github.com/vladimirraz/todo-api/internal/handler"
	"github.com/vladimirraz/todo-api/internal/service"
)

func main() {
	taskService := service.NewTaskService()
	taskHandler := handler.NewTaskHandler(taskService)
	mux := http.NewServeMux()
	mux.HandleFunc("/tasks", taskHandler.Tasks)
	mux.HandleFunc("/tasks/", taskHandler.Tasks)

	log.Println("Starting server at 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
