package main

import "fmt"

func reverseArray(arr []int) {
	i, j := 0, len(arr)-1
	for i < j {
		arr[i], arr[j] = arr[j], arr[i]
		i++
		j--
	}
}

func main() {
	arr := []int{1, 2, 3, 4, 5}
	reverseArray(arr)
	fmt.Println(arr) // [5 4 3 2 1]
}
