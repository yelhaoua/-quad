package main 
import "fmt"

func QuadA(x,y int) {
	for i := 1 ; i <= y ; i++ {
		if i == 1 || i == y {
			fmt.Printf("O")
		}else {
			fmt.Printf("|")
		}


		for j := 1 ; j <= y ; j++ {
			if i != 2{

				fmt.Printf("-")
			}else {
				fmt.Printf(" ")

			}
		

			
		}
		if i == 1 || i == y {
			fmt.Printf("O")
		}else {
			fmt.Printf("|")
		}
		fmt.Printf("\n")
	}
}

func main() {
	QuadA(5,1)
}