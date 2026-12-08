package task2

// SubarraySum возвращает число непрерывных подмассивов с суммой k
func SubarraySum(nums []int, k int) int {
	// Ключ — значение префиксной суммы
	// Значение — количество ее появлений
	freq := make(map[int]int)

	// Учитываем пустой префикс
	freq[0] = 1

	prefix := 0
	count := 0

	for _, value := range nums {

		// Вычисляем текущую префиксную сумму
		prefix += value

		// Ищем количество предыдущих префиксов,
		// разность с которыми равна k
		count += freq[prefix-k]

		// Запоминаем текущую префиксную сумму
		freq[prefix]++
	}

	return count
}
