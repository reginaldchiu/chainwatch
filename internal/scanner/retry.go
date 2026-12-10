package scanner

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidRetryPolicy  = errors.New("invalid retry policy")
	ErrEmptyRetryOperation = errors.New("retry operation cannot be nil")
)

type RetryPolicy struct {
	MaxRetries   int
	InitialDelay time.Duration
	MaxDelay     time.Duration
}

func (p RetryPolicy) Validate() error {
	if p.MaxRetries < 0 {
		return ErrInvalidRetryPolicy
	}

	if p.InitialDelay <= 0 {
		return ErrInvalidRetryPolicy
	}

	if p.MaxDelay < p.InitialDelay {
		return ErrInvalidRetryPolicy
	}

	return nil
}

func (p RetryPolicy) Delay(retryCount int) time.Duration {
	if retryCount <= 0 {
		return 0
	}

	delay := p.InitialDelay

	for i := 1; i < retryCount; i++ {
		if delay >= p.MaxDelay || delay > p.MaxDelay/2 {
			return p.MaxDelay
		}

		delay *= 2
	}

	if delay > p.MaxDelay {
		return p.MaxDelay
	}

	return delay
}

func Retry(
	ctx context.Context,
	policy RetryPolicy,
	operation func(context.Context) error,
) error {
	if err := policy.Validate(); err != nil {
		return err
	}

	if operation == nil {
		return ErrEmptyRetryOperation
	}

	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		err := operation(ctx)
		if err == nil {
			return nil
		}

		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}

		if attempt >= policy.MaxRetries {
			return fmt.Errorf("operation failed after %d retries: %w", policy.MaxRetries, err)
		}

		retryCount := attempt + 1
		delay := policy.Delay(retryCount)

		timer := time.NewTimer(delay)

		select {
		case <-timer.C:
			// Continue to the next attempt.
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		}
	}
}
