package main
import "fmt"

func main(){
	var m, n, x,
	fmt.Scan(&m,&n)
	terpilih = 1
	totalcommit = -1
	for i = 1; i <= m; i++ {
		total = 0
		for j = 1; j <= n; j++ {
			fmt.Scan(&x)
			total = total + x
		}
		if total > totalcommit {
			totalcommit = total
		