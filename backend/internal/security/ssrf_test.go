package security

import (
	"context"
	"errors"
	"testing"
)

func TestValidateURL(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want error
	}{
		{"public ip", "https://8.8.8.8/health", nil},
		{"loopback v4", "http://127.0.0.1:8080", ErrForbiddenTarget},
		{"loopback v6", "http://[::1]/", ErrForbiddenTarget},
		{"v4-mapped loopback", "http://[::ffff:127.0.0.1]/", ErrForbiddenTarget},
		{"localhost name", "http://localhost:3000", ErrForbiddenTarget},
		{"private 10/8", "http://10.0.0.5", ErrForbiddenTarget},
		{"private 192.168", "http://192.168.1.1", ErrForbiddenTarget},
		{"private 172.16", "http://172.16.0.1", ErrForbiddenTarget},
		{"cloud metadata", "http://169.254.169.254/latest/meta-data", ErrForbiddenTarget},
		{"cgnat", "http://100.64.0.1", ErrForbiddenTarget},
		{"unspecified", "http://0.0.0.0", ErrForbiddenTarget},
		{"ftp scheme", "ftp://8.8.8.8", ErrInvalidURL},
		{"credentials in url", "http://user:pass@8.8.8.8", ErrInvalidURL},
		{"no host", "http://", ErrInvalidURL},
		{"garbage", "not a url", ErrInvalidURL},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateURL(context.Background(), tc.url)
			if !errors.Is(err, tc.want) {
				t.Fatalf("ValidateURL(%q) = %v, want %v", tc.url, err, tc.want)
			}
		})
	}
}
