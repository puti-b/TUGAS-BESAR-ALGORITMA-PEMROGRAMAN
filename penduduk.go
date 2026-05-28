package main

import "fmt"

const NMAX = 100

type dataPenduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]dataPenduduk

func cariPenduduk(A tabPenduduk, n int, x int) int {
	var left, right, mid int

	left = 0
	right = n - 1

	for left <= right {
		mid = (left + right) / 2

		if x > A[mid].tahun {
			left = mid + 1
		} else if x < A[mid].tahun {
			right = mid - 1
		} else {
			return mid
		}
	}

	return -1
}

func main() {
	var A tabPenduduk
	var n, i, cari int

	fmt.Scan(&n)

	for i = 0; i < n; i++ {
		fmt.Scan(&A[i].nama, &A[i].tahun, &A[i].kota)
	}

	fmt.Scan(&cari)

	idx := cariPenduduk(A, n, cari)

	if idx != -1 {
		fmt.Println(A[idx].nama)
		fmt.Println(A[idx].tahun)
		fmt.Println(A[idx].kota)
		fmt.Printf("ditemukan di index ke-%d", idx)
	} else {
		fmt.Println("Data Tidak Ditemukan")
	}
}