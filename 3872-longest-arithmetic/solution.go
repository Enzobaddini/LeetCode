package longestarithmetic

func longestArithmetic(nums []int) int {
	n := len(nums)
	lenght := 0
	for s := 0; s+2 < n && n-s > lenght; s++ {
		for k := 0; k < 3; k++ {
			first, actual := nums[s], nums[s+1]-nums[s]
			if k == 1 {
				actual = nums[s+2] - nums[s+1]
				first = nums[s+1] - actual
			} else if k == 2 {
				if (nums[s+2]-nums[s])%2 != 0 {
					continue
				}
				actual = (nums[s+2] - nums[s]) / 2
			}
			flag, seq := 0, 0
			for i := s; i < n; i++ {
				if nums[i] != first+actual*(i-s) {
					if flag == 1 {
						break
					}
					flag = 1
				}
				seq++
			}
			if seq > lenght {
				lenght = seq
			}
		}
	}
	return lenght
}
