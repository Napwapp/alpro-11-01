package main
import "fmt"

type bilangan int
type desimal float64

func main () {
	var x bilangan
	var y desimal

	x = 6
	y = 6.5
	fmt.Print(x, y)
}