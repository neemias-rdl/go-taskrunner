/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"sync"
	"taskrunner/helpers"
	"taskrunner/tasks"
	"taskrunner/worker"
	"time"

	"github.com/spf13/cobra"
)

type Task = tasks.Task
type Stats = helpers.Stats

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Runs a list of jobs defined inline",
	Long: `
		A command that runs a predefined list of jobs defined inline, I.E. run task1 task2 task3.
		Can run tasks in parrallel (--parallel) or concurrently
	`,
	Run: func(cmd *cobra.Command, args []string) {
		startTime := time.Now()
		stats := Stats{
			StartTime: startTime,
		}

		parallel, err := cmd.Flags().GetBool("parallel")
		if err != nil {
			fmt.Printf("Error parsing flags: %s\n", err)
			return
		}

		if len(args) == 0 {
			fmt.Println("Please provide at least one task to run")
			return
		}

		// get tasks from args
		taskList := []Task{}

		for _, arg := range args {
			task, err := tasks.GetTaskByName(arg)
			if err != nil {
				fmt.Printf("Error: %s\n", err)
				return
			}

			taskList = append(taskList, task)
		}

		if parallel {
			runParallel(taskList)
		} else {
			runSequential(taskList)
		}

		requestStats := stats.FormatStats()
		fmt.Printf("%s", requestStats)
	},
}

func runParallel(taskList []Task) {
	// create wait group
	waitGroup := sync.WaitGroup{}

	workerCount := 3

	// create channels
	results := make(chan string, len(taskList))
	errors := make(chan error, len(taskList))
	jobs := make(chan Task, len(taskList))

	// add channels to wait group
	for workerID := 1; workerID <= workerCount; workerID++ {
		waitGroup.Add(1)
		go func(id int) {
			defer waitGroup.Done()
			worker.Worker(id, jobs, results, errors)
		}(workerID)
	}
	// feed jobs to channel
	for _, task := range taskList {
		jobs <- task
	}
	close(jobs)

	// wait for workers to finish
	waitGroup.Wait()
	close(results)
	close(errors)

	// print results
	for result := range results {
		fmt.Println(result)
	}
	// print errors
	for err := range errors {
		fmt.Printf("Error: %s\n", err)
	}
}

func runSequential(taskList []Task) {
	workerCount := 3

	for i, task := range taskList {
		workerID := (i % workerCount) + 1
		fmt.Printf("Worker %d started job %s\n", workerID, task.Name)
		result, err := task.Execute(workerID)
		if err != nil {
			fmt.Printf("Error: %s\n", err)
		}
		fmt.Printf("Worker %d finished job %s\n", workerID, task.Name)
		fmt.Println(result)
	}
}

func init() {
	rootCmd.AddCommand(runCmd)
	runCmd.Flags().BoolP("parallel", "p", false, "Run tasks in parallel")
	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// runCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// runCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
