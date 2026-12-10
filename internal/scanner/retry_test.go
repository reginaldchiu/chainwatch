package scanner

import (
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
