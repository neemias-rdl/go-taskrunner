package worker

import (
	"time"

	"taskrunner/tasks"
)

func Worker(id int, jobs <-chan tasks.Task, results chan<- string) {
	for job := range jobs {
		time.Sleep(time.Second)
		results <- job.Execute(id)
	}
}
