package main
immport "fmt"

type student struct {
	name string
	age int
	height int
}

func talleststudent(S []student, n int) string {
	maxheight := -1
	nama := ""
	
	for i := 0; i < n; i++ {
		if S[i].age == 18 {
			if S[i].height > maxheight{
				maxheight= S[i].height
				nama = S[i].name
			}
			
		}
	}
	return nama
}

func main() {
	var n int 
	fmt.Scan(&n)
	
	S := make([]student, n)
	
	for i := 0; i < n; i++ {
		fmt.Scan(&S[i].name, &S[i].age, &S[i].height)
	}
	
	hasil := talleststudent(S, n)
	fmt.Println(hasil)
}

