package reverseinteger

func reverse(x int) int {

	const maxInt32 = 1<<31 - 1
	const minInt32 = -1 << 31

	reversed := 0

	for x != 0 {
		digit := x % 10
		x /= 10

		if reversed > maxInt32/10 ||
			(reversed == maxInt32/10 && digit > 7) {
			return 0
		}

		if reversed < minInt32/10 ||
			(reversed == minInt32/10 && digit < -8) {
			return 0
		}

		reversed = reversed*10 + digit
	}

	return reversed
}
