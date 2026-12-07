package task

type Storage interface {
	Load() ([]Task, error)
	Save([]Task) error
}
