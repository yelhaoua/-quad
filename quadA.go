package main 
import "fmt"

func QuadA(x,y int) {
	for i := 0 ; i <y; i++ {
		for j := 0 ; j < x ; j++ {
			if i == 0 && j == 0 || i == 0 && j == x-1 || i == y -1 && j == 0 || i == y -1 && j == x-1 {
				fmt.Printf("O")
			}else if i > 0 && i < y -1 && j > 0 && j < x-1{
				fmt.Printf(" ")
			}else if i > 0 && i < y -1 {
				fmt.Printf("|")

			}else if i >= 0  && i <= y - 1 && j >= 0  && j <= x-1{
				fmt.Printf("-")
			}
		}
		fmt.Printf("\n")
	}
}

func main() {
	QuadA(6,1)
}