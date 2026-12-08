package task5

func isValidBrackets(s string) bool {
	prefix := 0

	for _, ch := range s {

		// Преобразуем скобки в числа
		switch ch {
		case '(':
			prefix++

		case ')':
			prefix--

		default:
			return false
		}

		// Закрывающих скобок стало больше,
		// чем открывающих
		if prefix < 0 {
			return false
		}
	}

	// Не должно оставаться незакрытых скобок
	return prefix == 0
}
