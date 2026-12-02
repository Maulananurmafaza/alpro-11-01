package main 

import "fmt"

const NMAX = 100
type arrInt [NMAX] int

func digitPuluhan (x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if digitPuluhan(A[i]) > digitPuluhan(A[idx]) ||
			(digitPuluhan(A[i]) == digitPuluhan(A[idx]) && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if digitPuluhan(A[i]) < digitPuluhan(A[idx]) ||
			(digitPuluhan(A[i]) == digitPuluhan(A[idx]) && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	idxMax := idxPuluhanMax(A, n)
	idxMin := idxPuluhanMin(A, n)

	fmt.Printf("Digit puluhan terbesar: %d\n", A[idxMax])
	fmt.Printf("Digit puluhan terkecil: %d\n", A[idxMin])
}