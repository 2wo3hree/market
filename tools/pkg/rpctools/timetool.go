package rpctools

import (
	"context"
	"time"
)

const defaultTimeout = 9 * time.Second

func TimeoutContext(ctx context.Context, timeIn time.Duration) time.Duration {
	if timeIn != 0 {
		return timeIn
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return defaultTimeout
	} else {
		return time.Until(deadline)
	}
}
