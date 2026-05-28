package main
import "fmt"

func seqsearch(A []int, n int, x int) int {
	
	for i := 0; i < n ; i++ {
		if A[i] == x {
			return i
		}
	}
	return -1 
}

func main() {
	data := []int{3, 7, 1, 9, 5}
	fmt.Println(seqsearch(data, len(data), 9))
	
}