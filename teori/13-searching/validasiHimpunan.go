package main

import "fmt"

const NMAX = 100

func validHimpunan(T [NMAX]int, n int) bool {
	for i := 0; i < n; i++ {
		for j := 0; j < i; j++ {
			if T[i] == T[j] {
				return false
			}
		}
	}
	return true
}

func main() {
	var T [NMAX]int
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}

	if validHimpunan(T, n) {
		fmt.Println("Valid")
	} else {
		fmt.Println("Tidak Valid")
	}
}