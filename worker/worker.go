package worker

import (
	"taskrunner/tasks"
)

func Worker(id int, jobs <-chan tasks.Task, results chan<- string) {
	for job := range jobs {
		results <- job.Execute(id)
	}
}
