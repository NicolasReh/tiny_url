package utils_test

import (
	"strings"
	"testing"
	"tiny_url/internal/utils"
)

func TestGenerateShortCode(t *testing.T) {
	tests := []struct {
		name   string
		length int
		valid  bool
	}{
		{"valid_length_6", 6, true},
		{"valid_length_1", 1, true},
		{"valid_length_10", 10, true},
		{"zero_length", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, err := utils.GenerateShortCode(tt.length)

			if err != nil {
				t.Errorf("GenerateShortCode() error = %v", err)
				return
			}

			if len(code) != tt.length {
				t.Errorf("GenerateShortCode() length = %v, want %v", len(code), tt.length)
			}

			if tt.length > 0 {
				charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
				for _, char := range code {
					if !strings.ContainsRune(charset, char) {
						t.Errorf("GenerateShortCode() contains invalid character: %c", char)
					}
				}
			}
		})
	}
}

func TestGenerateShortCodeUniqueness(t *testing.T) {
	codes := make(map[string]bool)
	iterations := 1000

	for i := 0; i < iterations; i++ {
		code, err := utils.GenerateShortCode(6)
		if err != nil {
			t.Errorf("GenerateShortCode() error = %v", err)
			return
		}

		if codes[code] {
			t.Errorf("GenerateShortCode() generated duplicate code: %s", code)
		}
		codes[code] = true
	}
}

func BenchmarkGenerateShortCode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = utils.GenerateShortCode(6)
	}
}
