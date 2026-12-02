package twosum

func twoSum(nums []int, target int) []int {

	seen := make(map[int]int)

	for i, value := range nums {

		remain := target - value

		if _, exists := seen[remain]; exists {
			return []int{seen[remain], i}
		}
		seen[value] = i
	}
	return nil
}
