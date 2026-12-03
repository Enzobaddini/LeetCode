package reverseinteger

import "testing"

func TestReverse(t *testing.T) {
	result := reverse(-120)
	expected := -21

	if result != expected {
		t.Errorf("reverse(-120) = %d; want %d", result, expected)
	}
}
