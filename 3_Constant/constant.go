package main
import "fmt"

const age = 30

func main(){
    
	const name string = "Golang" // const key ward used for constat the variable data
	
	const (
		port = 5001
		host = "Localhost"
	) // constat grouping

	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(host+":",port)
}