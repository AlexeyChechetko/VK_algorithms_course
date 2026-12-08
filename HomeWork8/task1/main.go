package task1

// PrefixSums возвращает префиксные суммы, начиная с нулевого префикса
func PrefixSums(arr []int) []int {
	n := len(arr)

	// На один элемент больше исходного массива,
	// поскольку сумма первых 0 элементов равна 0
	prefix := make([]int, n+1)

	for i, value := range arr {
		prefix[i+1] = prefix[i] + value
	}

	return prefix
}

// MaxSubarraySum возвращает максимальную сумму подмассива длины k
func MaxSubarraySum(arr []int, k int) int {
	n := len(arr)

	// Проверяем корректность длины подмассива
	if k <= 0 || k > n {
		panic("invalid subarray length")
	}

	// Строим массив префиксных сумм
	prefix := PrefixSums(arr)

	// Сумма первого подмассива длины k
	maxSum := prefix[k]

	// Перебираем оставшиеся подмассивы
	for i := 1; i <= n-k; i++ {

		// Сумма элементов arr[i : i+k]
		currentSum := prefix[i+k] - prefix[i]

		if currentSum > maxSum {
			maxSum = currentSum
		}
	}

	return maxSum
}
