package tasks

import "fmt"

type Task struct {
	Name    string
	Handler func(workerID int) string
}

func (t Task) Execute(workerID int) string {
	return t.Handler(workerID)
}

func GetTaskByName(name string) (Task, error) {
	for _, task := range ExistingTasks() {
		if task.Name == name {
			return task, nil
		}
	}
	return Task{}, fmt.Errorf("Task doesn't exist for identifier %s", name)
}

func ExistingTasks() []Task {
	return []Task{
		{
			Name: "task1",
			Handler: func(workerID int) string {
				return fmt.Sprintf("Worker %d executed task1", workerID)
			},
		},
		{
			Name: "task2",
			Handler: func(workerID int) string {
				return fmt.Sprintf("Worker %d executed task2", workerID)
			},
		},
		{
			Name: "task3",
			Handler: func(workerID int) string {
				return fmt.Sprintf("Worker %d executed task3", workerID)
			},
		},
	}
}
