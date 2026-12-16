package rotatedsortedarray

func search(nums []int, target int) int {
	i := 0
	f := len(nums) - 1

	for i <= f {

		piv := i + (f-i)/2

		if nums[piv] == target {
			return piv
		}

		if nums[i] <= nums[piv] {
			if nums[i] <= target && target < nums[piv] {
				f = piv - 1
			} else {
				i = piv + 1
			}
		} else {

			if nums[piv] < target && target <= nums[f] {
				i = piv + 1
			} else {
				f = piv - 1
			}
		}
	}
	return -1
}
