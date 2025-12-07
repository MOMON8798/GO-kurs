package database

import (
	"time"

	"github.com/BohdanBoriak/boilerplate-go-back/internal/domain"
	"github.com/upper/db/v4"
)

const TasksTableName = "tasks"

type task struct {
	Id          int64             `db:"id,omitempty"`
	UserId      int64             `db:"user_id"`
	Title       string            `db:"title"`
	Description *string           `db:"description,omitempty"`
	Status      domain.TaskStatus `db:"status"`
	Deadline    *time.Time        `db:"deadline,omitempty"`
	CreatedDate time.Time         `db:"created_date"`
	UpdatedDate time.Time         `db:"updated_date"`
	DeletedDate *time.Time        `db:"deleted_date,omitempty"`
}

type TaskRepository interface {
	Save(t domain.Task) (domain.Task, error)
	FindList(tf TasksFilters) ([]domain.Task, error)
	Find(id uint64) (domain.Task, error)
	Delete(id uint64) error
	Update(t domain.Task) (domain.Task, error)
}
type taskRepository struct {
	coll db.Collection
	sess db.Session
}

func NewTaskRepository(dbSession db.Session) TaskRepository {
	return taskRepository{
		coll: dbSession.Collection(TasksTableName),
		sess: dbSession,
	}
}

func (r taskRepository) Delete(id uint64) error {
	now := time.Now()
	err := r.coll.Find(db.Cond{"id": id, "deleted_date": nil}).Update(map[string]interface{}{
		"deleted_date": &now,
	})
	if err != nil {
		return err
	}
	return nil
}

func (r taskRepository) Update(t domain.Task) (domain.Task, error) {
	model := r.mapDomainToModel(t)
	model.UpdatedDate = time.Now()

	err := r.coll.Find(db.Cond{"id": model.Id, "deleted_date": nil}).Update(&model)
	if err != nil {
		return domain.Task{}, err
	}

	return r.mapModelToDomain(model), nil
}

func (r taskRepository) Save(t domain.Task) (domain.Task, error) {
	tsk := r.mapDomainToModel(t)
	tsk.CreatedDate = time.Now()
	tsk.UpdatedDate = time.Now()
	err := r.coll.InsertReturning(&tsk)
	if err != nil {
		return domain.Task{}, err
	}
	t = r.mapModelToDomain(tsk)
	return t, nil
}

func (r taskRepository) Find(id uint64) (domain.Task, error) {
	var t task
	err := r.coll.Find(db.Cond{"id": id, "deleted_date": nil}).One(&t)
	if err != nil {
		return domain.Task{}, err
	}

	return r.mapModelToDomain(t), nil
}

type TasksFilters struct {
	UserId   *int64
	Status   string
	Search   string
	DeadLine *time.Time
}

func (r taskRepository) FindList(tf TasksFilters) ([]domain.Task, error) {
	var tasks []task
	query := r.coll.Find(db.Cond{"user_id": tf.UserId, "deleted_date": nil})

	if tf.Status != "" {
		query = query.And(db.Cond{"status": tf.Status})
	}

	if tf.Search != "" {
		query = query.And(db.Cond{"title ilike": "%" + tf.Search + "%"})
	}

	err := query.All(&tasks)
	if err != nil {
		return nil, err
	}

	return r.mapModelToDomainsCollection(tasks), nil
}

func (r taskRepository) mapDomainToModel(t domain.Task) task {
	return task{
		Id:          t.Id,
		UserId:      t.UserId,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		Deadline:    t.Deadline,
		CreatedDate: t.CreatedDate,
		UpdatedDate: t.UpdatedDate,
		DeletedDate: t.DeletedDate,
	}
}
func (r taskRepository) mapModelToDomain(t task) domain.Task {
	return domain.Task{
		Id:          t.Id,
		UserId:      t.UserId,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status,
		Deadline:    t.Deadline,
		CreatedDate: t.CreatedDate,
		UpdatedDate: t.UpdatedDate,
		DeletedDate: t.DeletedDate,
	}
}

func (r taskRepository) mapModelToDomainsCollection(ts []task) []domain.Task {
	tasks := make([]domain.Task, len(ts))
	for i, t := range ts {
		tasks[i] = r.mapModelToDomain(t)
	}
	return tasks
}
