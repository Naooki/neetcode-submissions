func twoSum(nums []int, target int) []int {
    m := make(map[int]int)

	for i := range nums {
		if prev, ok := m[nums[i]]; ok {
			return []int{prev, i}
		}
		val := target - nums[i]
		m[val] = i
	}
	return []int{0,0}
}
