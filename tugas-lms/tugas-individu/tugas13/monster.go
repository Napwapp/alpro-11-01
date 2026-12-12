package main
import (
	"fmt"
	"strings"
)

const NMAX = 100

type Monster struct {
	Nama string
	HP, Attack, Defense, Speed int
}

type TabMonster [NMAX]Monster

func cariMaxMin(M TabMonster, n int) (string, string) {
	iMax, iMin := 0, 0

	for i := 1; i < n; i++ {
		if M[i].HP > M[iMax].HP {
			iMax = i
		}
		if M[i].HP < M[iMin].HP {
			iMin = i
		}
	}
	return M[iMax].Nama, M[iMin].Nama
}

func cariMonster(M TabMonster, n int, x string) int {
	x = strings.ToLower(x)
	
	for i := 0; i < n; i++ {
		if strings.ToLower(M[i].Nama) == x {
			return i
		}
	}
	return -1
}

func main() {
	var (
		M TabMonster
		n int
		x string
	)

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&M[i].Nama, &M[i].HP, &M[i].Attack, &M[i].Defense, &M[i].Speed)
	}
	fmt.Scan(&x)

	maxHP, minHP := cariMaxMin(M, n)
	idx := cariMonster(M, n, x)

	fmt.Println()
	fmt.Println(maxHP)
	fmt.Println(minHP)

	if idx == -1 {
		fmt.Println("Monster tidak ditemukan")
	} else {
		fmt.Printf("%s %d %d %d %d\n", M[idx].Nama, M[idx].HP, M[idx].Attack, M[idx].Defense, M[idx].Speed)
	}
}
