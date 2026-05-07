package tasks

import (
	"fmt"
	"math/rand"
	"time"
)

type Task struct {
	Name    string
	Handler func(workerID int) (string, error)
}

func (t Task) Execute(workerID int) (string, error) {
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
			Handler: func(workerID int) (string, error) {
				time.Sleep(time.Second)
				return fmt.Sprintf("Worker %d executed task1", workerID), nil
			},
		},
		{
			Name: "task2",
			Handler: func(workerID int) (string, error) {
				time.Sleep(time.Second)
				return fmt.Sprintf("Worker %d executed task2", workerID), nil
			},
		},
		{
			Name: "task3",
			Handler: func(workerID int) (string, error) {
				time.Sleep(time.Second)
				return fmt.Sprintf("Worker %d executed task3", workerID), nil
			},
		},
		{
			Name: "errorTask",
			Handler: func(workerID int) (string, error) {
				errChance := rand.Intn(100) + 1
				time.Sleep(time.Second)
				if errChance <= 20 {
					return "", fmt.Errorf("An error occurred while executing errorTask")
				}

				return fmt.Sprintf("Worker %d executed errorTask successfully", workerID), nil
			},
		},
		{
			Name: "randTimeTask",
			Handler: func(workerID int) (string, error) {
				modifier := rand.Intn(5) + 1
				time.Sleep(time.Duration(modifier) * time.Second)
				return fmt.Sprintf("Worker %d executed randTimeTask in %ds", workerID, modifier), nil
			},
		},
	}
}
