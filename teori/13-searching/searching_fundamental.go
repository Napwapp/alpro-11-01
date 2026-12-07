package main
import "fmt"

const nMax int = 1000
type tabInt[nMax]int

func main() {
	T := tabInt{18, 7, 25, 7 ,12, 31}
	n := 6
	aktif := T[:n]
	fmt.Println(aktif)
}