package main
import "fmt"

func main(){
	var n, i, temp, jcommit, tcommit, tstreak int
	
	fmt.Scan(&n)
	
	for i=1 ; i<=n ; i++{
		fmt.Scan(&jcommit)
		tcommit = tcommit + jcommit
		temp = jcommit
	}
	
	if temp > 0 {
		tstreak=tstreak+1
	} else {
		tstreak = 0
	}
	
	fmt.Println(tcommit, tstreak)

}