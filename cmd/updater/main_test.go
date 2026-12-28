package main

import (
	"errors"
	"testing"
	"time"
)

func TestNextDelay(t *testing.T) {
	for _, tc := range []struct {
		interval time.Duration
		err      error
		reused   bool
		want     time.Duration
	}{
		{24 * time.Hour, nil, false, 24 * time.Hour},
		{24 * time.Hour, nil, true, time.Hour},
		{24 * time.Hour, errors.New("failed"), true, 15 * time.Minute},
	} {
		if got := nextDelay(tc.interval, tc.err, tc.reused); got != tc.want {
			t.Errorf("nextDelay(%v, %v, %v) = %v, want %v", tc.interval, tc.err, tc.reused, got, tc.want)
		}
	}
}
