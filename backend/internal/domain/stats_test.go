package domain

import (
	"errors"
	"testing"
	"time"
)

func TestParseRange(t *testing.T) {
	cases := []struct {
		in     string
		bucket time.Duration
		err    error
	}{
		{"", 5 * time.Minute, nil},
		{"24h", 5 * time.Minute, nil},
		{"7d", time.Hour, nil},
		{"30d", 6 * time.Hour, nil},
		{"1y", 0, ErrInvalidRange},
		{"24H", 0, ErrInvalidRange},
	}
	for _, tc := range cases {
		r, err := ParseRange(tc.in)
		if !errors.Is(err, tc.err) {
			t.Fatalf("ParseRange(%q) err = %v, want %v", tc.in, err, tc.err)
		}
		if err == nil && r.Bucket != tc.bucket {
			t.Fatalf("ParseRange(%q) bucket = %v, want %v", tc.in, r.Bucket, tc.bucket)
		}
	}
}
