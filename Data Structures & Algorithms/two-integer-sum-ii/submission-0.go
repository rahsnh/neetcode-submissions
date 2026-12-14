func twoSum(numbers []int, target int) []int {
	i := 0
	j := len(numbers) - 1

	for {
		if i >= j{
			break
		}
		numSum := numbers[i] + numbers[j]
		if numSum == target {
			return []int{i+1, j+1}
		} else if numSum > target {
			j--
		} else {
			i++
		}
	}
	return []int{}
}
