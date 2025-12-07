package controllers

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/app"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/database"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/requests"
	"github.com/BohdanBoriak/boilerplate-go-back/internal/infra/http/resources"
)

type TaskController struct {
	taskService app.TaskService
}

func NewTaskController(ts app.TaskService) TaskController {
	return TaskController{
		taskService: ts,
	}
}

func (c TaskController) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if user.Id != uint64(task.UserId) {
			err := errors.New("access denied")
			Forbidden(w, err)
			return
		}

		err := c.taskService.Delete(uint64(task.Id))
		if err != nil {
			log.Printf("TaskController.Delete(c.taskService.Delete): %s", err)
			InternalServerError(w, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (c TaskController) Update() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if user.Id != uint64(task.UserId) {
			Forbidden(w, errors.New("access denied"))
			return
		}

		req, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			BadRequest(w, err)
			return
		}

		if req.Title != "" {
			task.Title = req.Title
		}
		if req.Description != nil {
			task.Description = req.Description
		}
		if req.Status != "" {
			task.Status = req.Status
		}
		if req.Deadline != nil {
			task.Deadline = req.Deadline
		}

		task.UpdatedDate = time.Now()

		updated, err := c.taskService.Update(task)
		if err != nil {
			InternalServerError(w, err)
			return
		}

		dto := resources.TaskDto{}.DomainToDto(updated)
		Success(w, dto)
	}
}

func (c TaskController) Save() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task, err := requests.Bind(r, requests.TaskRequest{}, domain.Task{})
		if err != nil {
			log.Printf("TaskController: %s", err)
			BadRequest(w, err)
			return
		}
		task.UserId = int64(user.Id)
		task.Status = domain.DoneTaskStatus
		task, err = c.taskService.Save(task)
		if err != nil {
			log.Printf("TaskController: %s", err)
			InternalServerError(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)
		Success(w, taskDto)
	}
}

func (c TaskController) Find() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)
		task := r.Context().Value(TaskKey).(domain.Task)

		if user.Id != uint64(task.UserId) {
			err := errors.New("access denied")
			Forbidden(w, err)
			return
		}

		taskDto := resources.TaskDto{}
		taskDto = taskDto.DomainToDto(task)
		Success(w, taskDto)
	}
}

func (c TaskController) FindList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(UserKey).(domain.User)

		status := ""
		if r.URL.Query().Has("status") {
			status = r.URL.Query().Get("status")
		}
		search := ""
		if r.URL.Query().Has("search") {
			status = r.URL.Query().Get("search")
		}

		userId := int64(user.Id)
		filters := database.TasksFilters{
			UserId: &userId,
			Status: status,
			Search: search,
		}

		tasks, err := c.taskService.FindList(filters)
		if err != nil {
			log.Printf("TaskController.FindList(c.taskService.FindList): %s", err)
			InternalServerError(w, err)
			return
		}

		tasksDto := resources.TasksDto{}
		tasksDto = tasksDto.DomainToDto(tasks)
		Success(w, tasksDto)
	}
}
