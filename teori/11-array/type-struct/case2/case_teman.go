package main
import "fmt"

type teman[100] string

func cetak(A teman, N int) {

}

func tulis(A *teman, M int) {
	//
}

func main() {
	var (
		t teman
		n int
	)

	fmt.Scan(&n)
	tulis(&t, n)
	cetak(t, n)
}