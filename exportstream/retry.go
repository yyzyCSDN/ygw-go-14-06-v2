package exportstream

import "time"

func AttemptTime(start time.Time, config RetryConfig, attempt int) time.Time {
	if attempt < 1 {
		attempt = 1
	}
	return start.Add(config.BaseDelay() * time.Duration(attempt))
}

func BuildRetrySchedule(start time.Time, config RetryConfig) []time.Time {
	attempts := config.MaxAttempts
	if attempts < 0 {
		attempts = 0
	}
	result := make([]time.Time, attempts)
	for index := range result {
		result[index] = AttemptTime(start, config, index+1)
	}
	return result
}
