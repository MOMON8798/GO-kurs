package domain

import "time"

type Task struct {
	Id          int64      `json:"id"`
	UserId      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Status      TaskStatus `json:"status"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	CreatedDate time.Time  `json:"created_date"`
	UpdatedDate time.Time  `json:"updated_date"`
	DeletedDate *time.Time `json:"deleted_date,omitempty"`
}

type TaskStatus string

const (
	NewTaskStatus        TaskStatus = "New"
	DoneTaskStatus       TaskStatus = "Done"
	InProgressTaskStatus TaskStatus = "In Progress"
)
