package task

type Task struct {
	ID    int
	Title string
	Done  bool
}

func (item *Task) Complete() { item.Done = true }
