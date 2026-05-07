package worker

import (
	"fmt"
	"time"

	"taskrunner/tasks"
)

func Worker(id int, jobs <-chan tasks.Task, results chan<- string) {
	for job := range jobs {
		fmt.Println("worker", id, "started job", job.Name)
		time.Sleep(time.Second)
		fmt.Println("worker", id, "finished job", job.Name)
		results <- job.Execute(id)
	}
}
