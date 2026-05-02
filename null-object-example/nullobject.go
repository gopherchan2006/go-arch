package main

import "fmt"

type Logger interface {
	Log(msg string)
}

type ConsoleLogger struct{}

func (ConsoleLogger) Log(msg string) {
	fmt.Println(msg)
}

type NullLogger struct{}

func (NullLogger) Log(msg string) {}

type Worker struct {
	logger Logger
}

func NewWorker(l Logger) *Worker {
	return &Worker{logger: l}
}

func (w *Worker) Process(task string) string {
	w.logger.Log("processing: " + task)
	result := "done: " + task
	w.logger.Log(result)
	return result
}
