package main

import (
	"fmt"

	"homework8/task2"
)

func main() {
	fmt.Println(task2.SubarraySum([]int{1, 2, 1, 2}, 3))
	fmt.Println(task2.SubarraySum([]int{1, -1, 0}, 0))
	fmt.Println(task2.SubarraySum([]int{0, 0, 0}, 0))
}
