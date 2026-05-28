//Puti Brilliana (103032500071)
//Yudiman Efendy (103032500039)
//Zhiya Fauzia FD (103032530009)
//Muhammad Farras Haidar (103032500101)
//Fachri Muthawwa (103032330141
//M. Alvan Rizky Pratama (103032300188)
package main
 
import "fmt"

const NMAX = 1080

type tabint [NMAX]int

func frekuensi(t tabint, n int, x int) int {
	var count, i int
	count = 0
	
	for i = 0; i < n; i++ {
		if x == t[i] {
			count = count + 1
		}
	}
	return count 
}

func memuatTable(t1 tabint, n int, t2 *tabint, m *int) {
	var i int
	*m = 10 
	
	for i = 0; i < *m; i++ {
		t2[i] = frekuensi(t1, n , i)
	
	}
} 

func modus(t tabint, n int) int {
	var tabFreg tabint
	var m, idx_max, i int
	memuatTable(t, n, &tabFreg, &m)
	idx_max = 0
	for i = idx_max + 1 ; i < m; i++ {
		if tabFreg[idx_max] < tabFreg[i] {
			idx_max = i
		}
	} 
	return idx_max
}

func main() {
	var n, i, hasil int
	var data tabint
	fmt.Scan(&n)
	
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i])
	}
		
	hasil = modus(data, n) 
	fmt.Print(hasil)
}