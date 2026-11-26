package task2

func pascalTriangle(n int) [][]int {
	// Для неположительного количества строк возвращаем пустой треугольник
	if n <= 0 {
		return [][]int{}
	}
	dp := make([][]int, n)
	for row := 0; row < n; row++ {
		// В строке с индексом row находится row + 1 элементов
		dp[row] = make([]int, row+1)
		// На обеих сторонах треугольника всегда стоят единицы
		dp[row][0], dp[row][row] = 1, 1
		for col := 1; col < row; col++ {
			// Внутренний элемент равен сумме двух элементов над ним
			dp[row][col] = dp[row-1][col-1] + dp[row-1][col]
		}
	}
	return dp
}
