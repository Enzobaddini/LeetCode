package countsay

import "strconv"

func countAndSay(n int) string {
	return countAndSayAux(n, "1")
}

func countAndSayAux(n int, ini string) string {
	if n == 1 {
		return ini
	} else {
		inter := ""
		count := 1

		for i := 0; i < len(ini)-1; i++ {

			if ini[i] == ini[i+1] {
				count++
			} else {
				inter += (strconv.Itoa(count) + string(ini[i]))
				count = 1
			}
		}

		inter += strconv.Itoa(count) + string(ini[len(ini)-1])

		return countAndSayAux(n-1, inter)
	}
}
