package worker

import (
	"fmt"
	"taskrunner/tasks"
	"time"
)

func Worker(id int, jobs <-chan tasks.Task, results chan<- string, errors chan<- error) {
	for job := range jobs {
		timeout := time.Duration(5) * time.Second

		type response struct {
			result string
			err    error
		}

		responseChan := make(chan response)

		go func() {
			result, err := job.Execute(id)
			responseChan <- response{result, err}
		}()

		select {
		case res := <-responseChan:
			if res.err != nil {
				errors <- res.err
			} else {
				results <- res.result
			}
		case <-time.After(timeout):
			errors <- fmt.Errorf("Worker %d timed out while executing job %s", id, job.Name)
		}
	}
}
