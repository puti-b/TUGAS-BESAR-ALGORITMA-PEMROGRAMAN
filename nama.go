package main

import "fmt"

const NMAX int = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n *int) {
	var i int

	fmt.Scan(&n)

	for i = 0; i < *n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int)strings {
	var i int

	for i = 0; i < n; i++ {
		if i == n-1 {
			fmt.Print(A[i], ".")
		} else {
			fmt.Print(A[i], ", ")
		}
	}

	fmt.Println()
}

func selectionSortAscend(A *arrString, n int) {
	var i, j, idxMin int
	var temp string

	for i = 0; i < n-1; i++ {

		idxMin = i

		for j = i + 1; j < n; j++ {

			if A[j] < A[idxMin] {
				idxMin = j
			}
		}

		temp = A[i]
		A[i] = A[idxMin]
		A[idxMin] = temp
	}
}

func selectionSortDescend(A *arrString, n int) {
	var i, j, idxMax int
	var temp string

	for i = 0; i < n-1; i++ {

		idxMax = i

		for j = i + 1; j < n; j++ {

			if A[j] > A[idxMax] {
				idxMax = j
			}
		}

		temp = A[i]
		A[i] = A[idxMax]
		A[idxMax] = temp
	}
}

func main() {
	var A arrString
	var n int

	bacaData(&A, &n)

	selectionSortAscend(&A, n)

	fmt.Println("Data setelah diurutkan secara Ascending:")
	cetakData(A, n)

	selectionSortDescend(&A, n)

	fmt.Println("Data setelah diurutkan secara Descending:")
	cetakData(A, n)
}