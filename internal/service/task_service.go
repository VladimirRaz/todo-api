package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/vladimirraz/todo-api/internal/model"
)

type TaskService struct {
	tasks  []model.Task
	mu     sync.Mutex
	nextID int
}

func NewTaskService() *TaskService {
	return &TaskService{
		tasks:  make([]model.Task, 0),
		nextID: 1,
	}
}
func (s *TaskService) GetAll() []model.Task {
	s.mu.Lock()

	defer s.mu.Unlock()
	return s.tasks
}
func (s *TaskService) Create(title string, description string) model.Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := model.Task{
		ID:          s.nextID,
		Title:       title,
		Description: description,
		Done:        false,
		CreatedAt:   time.Now(),
	}
	s.tasks = append(s.tasks, task)
	s.nextID++
	return task
}
func (s *TaskService) GetByID(id int) (model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, task := range s.tasks {
		if task.ID == id {
			return task, nil
		}
	}
	return model.Task{}, errors.New("task not found")
}
func (s *TaskService) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index, task := range s.tasks {
		if task.ID == id {
			s.tasks = append(s.tasks[:index], s.tasks[index+1:]...)
			return nil
		}
	}
	return errors.New("task not found")
}
func (s *TaskService) Update(id int, title, description string, done bool) (model.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, task := range s.tasks {
		if task.ID == id {
			task.Title = title
			task.Description = description
			task.Done = done
			s.tasks[i] = task
			return task, nil
		}
	}

	return model.Task{}, fmt.Errorf("task not found")
}
