package app

import (
	"log"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
)

type TaskService interface {
	Save(t domain.Task) (domain.Task, error)
	FindList(tf database.TasksFilters) ([]domain.Task, error)
	Find(id uint64) (interface{}, error)
	Delete(id uint64) error
	Update(t domain.Task) (domain.Task, error)
}
type taskService struct {
	taskRepo database.TaskRepository
}

func NewTaskService(tr database.TaskRepository) TaskService {
	return taskService{
		taskRepo: tr,
	}
}

func (s taskService) Delete(id uint64) error {
	err := s.taskRepo.Delete(id)
	if err != nil {
		log.Printf("taskService.Delete(s.taskRepo.Delete): %s", err)
		return err
	}
	return nil
}

func (s taskService) Update(t domain.Task) (domain.Task, error) {
	updated, err := s.taskRepo.Update(t)
	if err != nil {
		log.Printf("taskService.Update: %s", err)
		return domain.Task{}, err
	}
	return updated, nil
}

func (s taskService) Save(t domain.Task) (domain.Task, error) {
	task, err := s.taskRepo.Save(t)
	if err != nil {
		log.Printf("Error saving task: %s", err)
		return domain.Task{}, err
	}

	return task, nil
}

func (s taskService) FindList(tf database.TasksFilters) ([]domain.Task, error) {
	tasks, err := s.taskRepo.FindList(tf)
	if err != nil {
		log.Printf("taskService.FindList(s.taskRapo.Save): %s", err)
		return nil, err
	}

	return tasks, nil
}

func (s taskService) Find(id uint64) (interface{}, error) {
	task, err := s.taskRepo.Find(id)
	if err != nil {
		log.Printf("taskService.Find(s.taskRapo.Find): %s", err)
		return nil, err
	}

	return task, nil
}
