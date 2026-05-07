package worker

import (
	"taskrunner/tasks"
)

func Worker(id int, jobs <-chan tasks.Task, results chan<- string, errors chan<- error) {
	for job := range jobs {
		result, err := job.Execute(id)
		if err != nil {
			errors <- err
		} else {
			results <- result
		}
	}
}
