package countsay

import (
	"fmt"
	"testing"
)

func TestCountSay(t *testing.T) {
	tests := []struct {
		number int
		answer string
	}{
		{4, "1211"},
		{1, "1"},
	}
	for i, tt := range tests {
		t.Run(fmt.Sprintf("Case_%d", i), func(t *testing.T) {
			result := countAndSay(tt.number)
			if result != tt.answer {
				t.Errorf("Result: %s, Want: %s", result, tt.answer)
			}
		})
	}
}
