package main
import "fmt"

const NMAX = 20

type tabInt [NMAX]int

func baca(A *tabInt, n *int) {
	*n = 0
	var x int
	for {
		fmt.Scan(&x)
		if x <= 0 || *n >= NMAX {
			break
		}
		A[*n] = x
		*n++
	}
}

func cetakElemen(A tabInt, n int) {
	fmt.Print("Elemen array:")
	for i := 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()
}

func maksimum(A tabInt, n int) int {
	max := A[0]
	for i := 1; i < n; i++ {
		if A[i] > max {
			max = A[i]
		}
	}
	return max
}

func minimum(A tabInt, n int) int {
	min := A[0]
	for i := 1; i < n; i++ {
		if A[i] < min {
			min = A[i]
		}
	}
	return min
}

func cetakInfo(A tabInt, n int) {
	fmt.Println("Nilai maksimum:", maksimum(A, n))
	fmt.Println("Nilai minimum:", minimum(A, n))
	fmt.Println("Banyak elemen:", n)
}

func main() {
	var A tabInt
	var n int

	baca(&A, &n)
	cetakElemen(A, n)
	cetakInfo(A, n)
}