package task3

func findMaxLength(nums []int) int {
	// Ключ — префиксная сумма
	// Значение — индекс ее первого появления
	firstOccurrence := make(map[int]int)

	// Пустой префикс имеет длину 0
	firstOccurrence[0] = 0

	prefix := 0
	maxLength := 0

	for i, value := range nums {

		// Преобразуем 0 в -1, не изменяя массив
		if value == 0 {
			prefix--
		} else {
			prefix++
		}

		// Индекс текущей префиксной суммы
		position := i + 1

		if first, exists := firstOccurrence[prefix]; exists {

			// Между двумя одинаковыми префиксами
			// сумма элементов равна нулю
			length := position - first

			if length > maxLength {
				maxLength = length
			}

		} else {
			// Сохраняем только первое появление
			firstOccurrence[prefix] = position
		}
	}

	return maxLength
}
