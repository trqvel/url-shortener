package random

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewRandomString_LengthAndCharset(t *testing.T) {
	sizes := []int{1, 5, 10, 20, 30}
	for _, n := range sizes {
		s := NewRandomString(n)
		assert.Len(t, s, n)
		for i := 0; i < len(s); i++ {
			assert.Contains(t, let, string(s[i]))
		}
	}
}

func TestNewRandomString_Uniqueness(t *testing.T) {
	n := 10
	seen := make(map[string]struct{})
	for i := 0; i < 1000; i++ {
		s := NewRandomString(n)
		if _, ok := seen[s]; ok {
			t.Fatalf("collision: %q", s)
		}
		seen[s] = struct{}{}
	}
}
