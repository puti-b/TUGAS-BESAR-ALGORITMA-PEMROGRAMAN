package main

import "fmt"

const NMAX = 10

type tabInt [NMAX]int

func bacaData(A *tabInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A tabInt, n int) {
	fmt.Print("Data Bilangan: ")
	for i := 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}

func sequentialSearch(A tabInt, n int, x int) bool {
	for i := 0; i < n; i++ {
		if A[i] == x {
			return true
		}
	}
	return false
}

func frekuensiBilangan(A tabInt, n int, x int) int {
	count := 0
	for i := 0; i < n; i++ {
		if A[i] == x {
			count++
		}
	}
	return count
}

func main() {
	var A tabInt
	var n, x int

	fmt.Scan(&x) 
	fmt.Scan(&n) 

	bacaData(&A, n)

	cetakData(A, n)

	if sequentialSearch(A, n, x) {
		freq := frekuensiBilangan(A, n, x)
		fmt.Println("Hasil pencarian: Bilangan ditemukan.")
		fmt.Println("Terdapat", freq, "bilangan", x)
	} else {
		fmt.Println("Hasil pencarian: Bilangan tidak ditemukan")
	}
}