package findfirstindex

import "testing"

func TestFirstIndex(t *testing.T) {
	tests := []struct {
		haystack string
		needle   string
		answer   int
	}{
		{"sadbutsad", "sad", 0},
		{"egg", "egg", 0},
		{"leetcode", "leeto", -1},
	}
	for _, tt := range tests {
		t.Run(tt.haystack, func(t *testing.T) {
			result := strStr(tt.haystack, tt.needle)
			if result != tt.answer {
				t.Errorf("First Occurrence = %d, want %d", result, tt.answer)
			}
		})
	}
}
