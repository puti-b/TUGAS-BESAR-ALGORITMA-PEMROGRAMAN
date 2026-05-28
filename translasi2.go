package main

import "fmt"

func SeqSearch(T []int, N int, X int) int {
	idx := -1
	k := 0

	for idx == -1 && k < N {
		if T[k] == X {
			idx = k
		}
		k = k + 1
	}

	return idx
}

func main() {
	data := []int{3, 7, 1, 9, 5}

	fmt.Println(SeqSearch(data, len(data), 9)) 
	fmt.Println(SeqSearch(data, len(data), 4)) 
}
