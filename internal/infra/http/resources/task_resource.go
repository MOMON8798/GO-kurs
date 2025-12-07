package resources

import (
	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
)

type TaskDto struct {
	Id          uint64            `json:"id"`
	UserId      uint64            `json:"user_id"`
	Title       string            `json:"title"`
	Description *string           `json:"description,omitempty"`
	Status      domain.TaskStatus `json:"status"`
	Deadline    *int64            `json:"deadline,omitempty"`
}
type ShortTaskDto struct {
	Id       uint64            `json:"id"`
	Title    string            `json:"title"`
	Status   domain.TaskStatus `json:"status"`
	Deadline *int64            `json:"deadline,omitempty"`
}

type TasksDto struct {
	Tasks []TaskDto `json:"tasks"`
}

func (d TasksDto) DomainToDto(ts []domain.Task) TasksDto {
	tasks := make([]TaskDto, len(ts))
	for i, t := range ts {
		tasks[i] = TaskDto{}.DomainToDto(t)
	}
	return TasksDto{
		Tasks: tasks,
	}
}

func (d TaskDto) DomainToDto(t domain.Task) TaskDto {
	return TaskDto{
		Id:          uint64(t.Id),
		UserId:      uint64(t.UserId),
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		Deadline:    nil,
	}
}
