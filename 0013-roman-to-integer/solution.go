package romantointeger

var alg = map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
var sub = map[string]int{"IV": 4, "IX": 9, "XL": 40, "XC": 90, "CD": 400, "CM": 900}

func romanToInt(s string) int {
	total := 0

	for i := 0; i < len(s); i++ {
		if i+1 < len(s) {
			if v, ok := sub[s[i:i+2]]; ok {
				total += v
				i++
				continue
			}
		}
		total += alg[s[i]]
	}
	return total
}
