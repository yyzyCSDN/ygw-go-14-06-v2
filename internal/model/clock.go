package model

import "time"

type Clock interface{ Now() time.Time }

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }

type FixedClock struct{ Current time.Time }

func (c *FixedClock) Now() time.Time { return c.Current }

func (c *FixedClock) Advance(delta time.Duration) { c.Current = c.Current.Add(delta) }
