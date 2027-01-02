package site

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateName(t *testing.T) {
	tests := []struct {
		name  string
		valid bool
	}{
		{"ab", false},
		{"abc", true},
		{strings.Repeat("a", 40), true},
		{strings.Repeat("a", 41), false},
		{"my-site-2", true},
		{"Bad_Name", false},
		{"-demo", false},
		{"demo-", false},
		{"a--b", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.name)
			if tt.valid && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.valid && !errors.Is(err, ErrInvalid) {
				t.Errorf("got %v, want ErrInvalid", err)
			}
		})
	}
}

func TestNormalizeTitle(t *testing.T) {
	accents := strings.Repeat("á", 100) // 100 characters, 200 bytes

	tests := []struct {
		name, title, want string
		wantErr           error
	}{
		{"removes spaces", " Hello  ", "Hello", nil},
		{"only spaces", "   ", "", ErrInvalid},
		{"100 characters", accents, accents, nil},
		{"101 characters", accents + "á", "", ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeTitle(tt.title)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
