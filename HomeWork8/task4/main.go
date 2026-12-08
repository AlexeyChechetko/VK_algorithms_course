package task4

func findRotationIndex(arr []int) int {
	if len(arr) == 0 {
		return -1
	}

	left := 0
	right := len(arr) - 1

	// Инвариант цикла:
	// хотя бы один минимальный элемент
	// находится на отрезке [left, right]
	for left < right {

		mid := left + (right-left)/2

		if arr[mid] > arr[right] {

			// Минимальный элемент находится справа
			left = mid + 1

		} else if arr[mid] < arr[right] {

			// Минимальный элемент находится слева
			// либо непосредственно на позиции mid
			right = mid

		} else {

			// При равенстве элементов нельзя
			// однозначно выбрать половину массива
			right--
		}
	}

	// Границы сошлись на минимальном элементе
	return left
}
