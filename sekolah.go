package main

import "fmt"

const NMAX = 100

type tabMurid [NMAX]string

func search(A tabMurid, n int, x string) int{
	var left, right, mid int
	var found int
	
	left = 0
	right = n - 1
	found = -1 
	
	for left <= right && found == -1 {
		mid = (left + right)/2
		
		if x > A[mid] {
			left = mid + 1
		} else if x < A[mid]{
			right = mid - 1
		} else {
			found = mid
		}
	}
	return found
}



func main() {
	var n, i int
	var A tabMurid
	var cari string
	fmt.Scan(&n)
	
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	
	fmt.Scan(&cari)
	
	idx := search(A, n, cari)
	
	if idx != -1 {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", idx+1)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}
	
}
