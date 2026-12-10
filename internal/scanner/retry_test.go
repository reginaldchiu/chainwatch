package scanner

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryPolicyValidate(t *testing.T) {
	tests := []struct {
		name    string
		policy  RetryPolicy
		wantErr bool
	}{
		{
			name: "valid policy",
			policy: RetryPolicy{
				MaxRetries:   3,
				InitialDelay: time.Second,
				MaxDelay:     10 * time.Second,
			},
		},
		{
			name: "negative retires",
			policy: RetryPolicy{
				MaxRetries:   -1,
				InitialDelay: time.Second,
				MaxDelay:     10 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "zero initial delay",
			policy: RetryPolicy{
				MaxRetries:   3,
				InitialDelay: 0,
				MaxDelay:     10 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "max delay smaller than initial delay",
			policy: RetryPolicy{
				MaxRetries:   3,
				InitialDelay: 5 * time.Second,
				MaxDelay:     time.Second,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.policy.Validate()

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidRetryPolicy) {
					t.Fatalf("expected ErrInvalidRetryPolicy, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestRetryPolicyDelay(t *testing.T) {
	policy := RetryPolicy{
		MaxRetries:   5,
		InitialDelay: time.Second,
		MaxDelay:     8 * time.Second,
	}

	tests := []struct {
		retryCount int
		want       time.Duration
	}{
		{retryCount: 0, want: 0},
		{retryCount: 1, want: time.Second},
		{retryCount: 2, want: 2 * time.Second},
		{retryCount: 3, want: 4 * time.Second},
		{retryCount: 4, want: 8 * time.Second},
		{retryCount: 5, want: 8 * time.Second},
		{retryCount: 6, want: 8 * time.Second},
	}

	for _, tt := range tests {
		t.Run(time.Duration(tt.retryCount).String(), func(t *testing.T) {
			got := policy.Delay(tt.retryCount)

			if got != tt.want {
				t.Errorf("Delay(%d) = %v, want %v", tt.retryCount, got, tt.want)
			}
		})
	}
}

func TestRetry(t *testing.T) {
	errTemporary := errors.New("temporary RPC error")

	tests := []struct {
		name       string
		maxRetries int
		operation  func(*int) func(context.Context) error
		wantCalls  int
		wantErr    error
	}{
		{
			name:       "first attempt succeeds",
			maxRetries: 3,
			operation: func(callCount *int) func(context.Context) error {
				return func(ctx context.Context) error {
					(*callCount)++
					return nil
				}
			},
			wantCalls: 1,
		},
		{
			name:       "first attempt fails and second succeeds",
			maxRetries: 3,
			operation: func(callCount *int) func(context.Context) error {
				return func(ctx context.Context) error {
					(*callCount)++

					if *callCount == 1 {
						return errTemporary
					}

					return nil
				}
			},
			wantCalls: 2,
		},
		{
			name:       "all attempts fail",
			maxRetries: 3,
			operation: func(callCount *int) func(context.Context) error {
				return func(ctx context.Context) error {
					(*callCount)++
					return errTemporary
				}
			},
			wantCalls: 4,
			wantErr:   errTemporary,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			callCount := 0

			policy := RetryPolicy{
				MaxRetries:   tt.maxRetries,
				InitialDelay: time.Millisecond,
				MaxDelay:     5 * time.Millisecond,
			}

			err := Retry(
				context.Background(),
				policy,
				tt.operation(&callCount),
			)

			if callCount != tt.wantCalls {
				t.Errorf("operation called %d times, want %d", callCount, tt.wantCalls)
			}

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
			} else if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestRetryContextAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	callCount := 0

	policy := RetryPolicy{
		MaxRetries:   3,
		InitialDelay: time.Millisecond,
		MaxDelay:     5 * time.Millisecond,
	}

	err := Retry(ctx, policy, func(ctx context.Context) error {
		callCount++
		return nil
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if callCount != 0 {
		t.Errorf("operation called %d times, want 0", callCount)
	}
}

func TestRetryCancelDuringWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	callCount := 0

	policy := RetryPolicy{
		MaxRetries:   3,
		InitialDelay: time.Second,
		MaxDelay:     5 * time.Second,
	}

	err := Retry(ctx, policy, func(ctx context.Context) error {
		callCount++

		if callCount == 1 {
			time.AfterFunc(20*time.Millisecond, cancel)
		}

		return errors.New("temporary RPC error")
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if callCount != 1 {
		t.Errorf("operation called %d times, want 1", callCount)
	}
}
