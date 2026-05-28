package main
import "fmt"

func main() {
	const NMAX = 10
	var n int

	fmt.Print("Masukkan jumlah data: ")
	fmt.Scan(&n)

	if n > NMAX {
		n = NMAX
	}

	A := make([]int, n)

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	min := 0

	for i := 1; i < n; i++ {
		if A[i] < A[min] {
			min = i
		}
	}

	fmt.Println(A[min], min)
}