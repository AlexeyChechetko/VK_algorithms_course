package task4

func longestPalindrome(s string) string {
	// Используем руны
	chars := []rune(s)
	n := len(chars)
	if n == 0 {
		return ""
	}
	// dp[left][right] показывает, является ли подстрока от left до right палиндромом
	dp := make([][]bool, n)
	for i := 0; i < n; i++ {
		dp[i] = make([]bool, n)
		// Каждый отдельный символ является палиндромом,
		// поэтому диагональные элементы равны true
		dp[i][i] = true
	}
	start, longest := 0, 1
	// Заполняем таблицу по возрастанию длины: внутренняя подстрока уже проверена
	for length := 2; length <= n; length++ {
		for left := 0; left <= n-length; left++ {
			right := left + length - 1
			// Для двух символов достаточно равенства концов
			// Для большей длины внутренняя подстрока тоже должна быть палиндромом
			dp[left][right] = chars[left] == chars[right] &&
				(length == 2 || dp[left+1][right-1])
			if dp[left][right] && length > longest {
				// При равной длине оставляем самый левый из найденных палиндромов
				start, longest = left, length
			}
		}
	}
	return string(chars[start : start+longest])
}
