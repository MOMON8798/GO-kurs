package requests

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
)

type TaskRequest struct {
	Title       string  `json:"title" validate:"required,min=1"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=1000"`
	Deadline    *int64  `json:"deadline,omitempty" validate:"omitempty,datetime"`
}

func (r TaskRequest) ToDomainModel() (interface{}, error) {
	var deadline time.Time
	if r.Deadline != nil {
		if *r.Deadline != 0 {
			deadline = time.Unix(int64(*r.Deadline), 0)
		}
	}

	var dl *time.Time
	if !deadline.IsZero() {
		dl = &deadline
	}
	return domain.Task{
		Title:       r.Title,
		Description: r.Description,
		Deadline:    dl,
	}, nil
}
