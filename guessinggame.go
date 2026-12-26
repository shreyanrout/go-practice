package main 
import (
	"fmt"
	"math/rand"
)
       
func main(){
	var random_num, a int
	random_num = rand.Intn(50)

	fmt.Println("Enter your guessed number: ")
	fmt.Scanln(&a,"Enter your guessed number: ")

	if random_num == a{
		fmt.Println("You win")
	} else {
		fmt.Println("Wrong, Number to be guessed was: ",random_num)
	}
	

}