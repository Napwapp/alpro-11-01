package main
import "fmt"

type balok struct {
	p,l,t,volume,luas int
}

func hitungLuasBalok(b balok) int {
	return 2 * (b.p*b.l + b.p*b.t + b.l*b.t) 
}

func hitungVolumeBalok(b balok ) int {
	return b.p * b.l * b.t
}

func main() {
	var b balok
	fmt.Scan(&b.p, &b.l, &b.t)

	fmt.Println("Luas balok: ", hitungLuasBalok(b))
	fmt.Println("Volume balok: ", hitungVolumeBalok(b))
}