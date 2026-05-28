//Puti Brilliana (103032500071)
//Yudiman Efendy (103032500039)
//Zhiya Fauzia FD (103032530009)
//Muhammad Farras Haidar (103032500101)
//Fachri Muthawwa (103032330141
//M. Alvan Rizky Pratama (103032300188)

package main

import "fmt"

type tabbunga [100] string

func main() {
  var n,a int
  var data tabbunga
  var bunga string
  fmt.Print("Banyak bunga : ")
  fmt.Scan (&n)
  fmt.Println ("Nama-nama bunga")
  for i:= 0;i<n;i++{
      fmt.Scan (&data[i])
  }
  fmt.Printf ("1. Rename \n2. Delete \n")
  fmt.Print("Pilihan :")
  fmt.Scan(&a)
  fmt.Print("Nama bunga awal :")
  fmt.Scan (&bunga)
  if a ==1 {
      rename(&data,n,bunga)
  }else if a == 2{
      delate(&data,n,bunga)
  }
}
func cari (t tabbunga ,n int, bunga string )int {
    var i, found int
    found = -1
    i=0
    for i<n && found ==-1{
        if t[i]==bunga {
            found = i
        }
        i++
    }
    return found
}
func rename(t *tabbunga, n int , x string){
    var found,i int 
    found = cari (*t,n,x)
    if found ==-1 {
        fmt.Print("Bunga tidak ditemukan")
    }else{
        fmt.Print("Ganti nama bunga : ")
        fmt.Scan(&t[found])
        for i=0 ; i<n;i++{
        fmt.Print(t[i]," ")
        }
    }

}
func delate(t *tabbunga, n int , x string){
    var i, found int 
    found =cari (*t,n,x)
    if found ==-1 {
        fmt.Print("Bunga tidak ditemukan")
    }else{
        i = found 
        for i<= n-2 {
            t[i]=t[i+1]
            i++
        }
        n--
        for i=0 ; i<n;i++{
        fmt.Print(t[i], " ")
    }
    }
   
}