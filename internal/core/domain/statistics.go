package domain

import "time"

type Statistics struct {
	TasksCreated              int
	TasksCompleted            int
	CompletedTasksRate        *float64
	AverageTaskCompletionTime *time.Duration
}

func NewStatistics(
	tasksCreated int,
	tasksCompleted int,
	completedTasksRate *float64,
	averageTaskCompletionTime *time.Duration,
) Statistics {
	return Statistics{
		TasksCreated:              tasksCreated,
		TasksCompleted:            tasksCompleted,
		CompletedTasksRate:        completedTasksRate,
		AverageTaskCompletionTime: averageTaskCompletionTime,
	}
}
