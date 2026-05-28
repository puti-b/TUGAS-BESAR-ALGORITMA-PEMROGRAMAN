package main
import "fmt"

func seqsearch(T []int, N int, X int) bool {
	ketemu := false
	k := 0
	
	for !ketemu && k < N {
		ketemu = (T[k] == X)
		k = k + 1
	}
	
	return ketemu
}

func main() {
	data := []int{3, 7, 1, 9, 5}
	
	fmt.Println(seqsearch(data, len(data), 9)) 
	fmt.Println(seqsearch(data, len(data), 4))
}