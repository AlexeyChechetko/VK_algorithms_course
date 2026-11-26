package task3

import "math"

func coinChange(coins []int, amount int) int {
	// Оставляем запас для прибавления единицы в переходе
	const maxInt = math.MaxInt - 1
	// Создаем массив dp длиной amount + 1 и заполняем его
	dp := make([]int, amount+1)
	for i := 0; i <= amount; i++ {
		dp[i] = maxInt
	}
	dp[0] = 0 // Базовый случай: для суммы 0 нужно 0 монет

	// Перебираем все суммы от 1 до amount
	for i := 1; i <= amount; i++ {
		// Проверяем каждую монету
		for _, coin := range coins {
			// Если монета может быть использована для текущей суммы
			if coin <= i {
				// Обновляем минимальное количество монет
				dp[i] = min(dp[i], dp[i-coin]+1)
			}
		}
	}

	// Если сумму нельзя составить, возвращаем -1
	if dp[amount] == maxInt {
		return -1
	}
	return dp[amount]
}
