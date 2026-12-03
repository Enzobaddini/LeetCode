package romantointeger

import "testing"

func TestRomanToInt(t *testing.T) {
	tests := []struct {
		number  string
		decimal int
	}{
		{"III", 3},
		{"LVIII", 58},
		{"MCMXCIV", 1994},
	}

	for _, tt := range tests {
		t.Run(tt.number, func(t *testing.T) {
			result := romanToInt(tt.number)
			if result != tt.decimal {
				t.Errorf("romanToInt = %d, want %d", result, tt.decimal)
			}

		})
	}

}
