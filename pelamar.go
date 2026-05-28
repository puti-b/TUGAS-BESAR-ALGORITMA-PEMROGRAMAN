package main

import "fmt"

const NMAX int = 100

type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func inputData(A *applicants, n *int) {
	var stop string

	*n = 0

	for {
		fmt.Scan(&stop)

		if stop == "END" {
			break
		}

		A[*n].id = stop
		fmt.Scan(
			&A[*n].name,
			&A[*n].testGrade,
			&A[*n].testDuration,
		)

		*n++
	}
}

func printData(A applicants, n int) {
	var i int

	for i = 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n",
			A[i].id,
			A[i].name,
			A[i].testGrade,
			A[i].testDuration,
		)
		
	}
}

func sortData(A *applicants, n int) {
	var i, j int
	var temp applicant

	for i = 0; i < n-1; i++ {
		for j = 0; j < n-i-1; j++ {

			if A[j].testGrade < A[j+1].testGrade {

				temp = A[j]
				A[j] = A[j+1]
				A[j+1] = temp

			} else if A[j].testGrade == A[j+1].testGrade {

				if A[j].testDuration > A[j+1].testDuration {

					temp = A[j]
					A[j] = A[j+1]
					A[j+1] = temp
				}
			}
		}
	}
}

func main() {
	var A applicants
	var n int

	inputData(&A, &n)

	fmt.Println("Data awal:")
	printData(A, n)

	sortData(&A, n)

	fmt.Println()
	fmt.Println("Data setelah sortir:")

	printData(A, n)
}
