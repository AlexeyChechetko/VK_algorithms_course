package task1

func findLengthOfLCIS(nums []int) int {
	// В пустом массиве нет ни одного элемента последовательности
	if len(nums) == 0 {
		return 0
	}
	// current - длина участка, заканчивающегося на текущем элементе
	// longest - максимальная длина среди уже рассмотренных участков
	current, longest := 1, 1
	for i := 1; i < len(nums); i++ {
		if nums[i-1] < nums[i] {
			// Если соседние элементы возрастают, продолжаем текущий участок
			current++
		} else {
			// Иначе начинаем новый участок с текущего элемента
			current = 1
		}
		longest = max(longest, current)
	}
	return longest
}
