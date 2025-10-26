package storage

type Task struct {
	ID              int    // ID задачи
	ResponsibleID   int    // id ответственного
	ResponsibleName string // имя ответственного
	DueDate         int64  // срок выполнения задачи (Unix timestamp)
	AssignedAt      int64  // срок постановки задачи / дата назначения (Unix timestamp)
	Context         string // контекст / описание задачи
}

type Interface interface {
	Tasks() ([]Task, error)
	AddTask(Task) error
	UpdateTask(Task) error
	DeleteTask(Task) error
}
