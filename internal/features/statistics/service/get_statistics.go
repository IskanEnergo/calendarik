package statistics_service

import (
	"context"
	"fmt"
	"time"

	"github.com/IskanEnergo/calendarik/internal/core/domain"
	core_errors "github.com/IskanEnergo/calendarik/internal/core/errors"
)

func (s *StatisticsService) GetStatistics(
	ctx context.Context,
	userID *int,
	from *time.Time,
	to *time.Time) (domain.Statistics, error) {

	if from != nil && to != nil {
		if !from.Before(*to) {
			return domain.Statistics{}, fmt.Errorf("`from` must be before `to`%w", core_errors.ErrInvalidArgument)
		}
	}

	tasks, err := s.statisticsRepository.GetTasks(ctx, userID, from, to)
	if err != nil {
		return domain.Statistics{}, fmt.Errorf("get tasks from repository: %w", err)
	}

	statistics := calcStatistics(tasks)

	return statistics, nil

}

func calcStatistics(tasks []domain.Task) domain.Statistics {
	if len(tasks) == 0 {
		return domain.NewStatistics(0, 0, nil, nil)
	}

	tasksCreated := len(tasks)
	var (
		avgTaskTime             *time.Duration
		tasksCompleted          int
		totalTaskCompletionTime time.Duration
	)

	for _, t := range tasks {
		if t.Completed {
			tasksCompleted++
			if t.CompletedAt != nil {
				totalTaskCompletionTime += t.CompletedAt.Sub(t.CreatedAt)
			}
		}
	}

	taskCompletionRate := float64(tasksCompleted) / float64(tasksCreated) * 100

	if tasksCompleted > 0 {
		avgTaskTime = new(totalTaskCompletionTime / time.Duration(tasksCompleted))
	}

	return domain.NewStatistics(
		tasksCreated,
		tasksCompleted,
		&taskCompletionRate,
		avgTaskTime,
	)
}
