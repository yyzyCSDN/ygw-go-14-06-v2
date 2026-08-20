package policy

import "time"

type Retention struct {
	Keep   int
	MaxAge time.Duration
}

func (p Retention) ShouldExpire(created, now time.Time, rank int, protected bool) bool {
	if protected || rank < p.Keep {
		return false
	}
	return p.MaxAge <= 0 || now.Sub(created) >= p.MaxAge
}

type Retry struct {
	MaxAttempts int
	BaseDelay   time.Duration
}

func (p Retry) Delay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if p.MaxAttempts > 0 && attempt > p.MaxAttempts {
		return 0
	}
	return p.BaseDelay * time.Duration(attempt)
}
