### Tugas Minggu 13
#### Maulana Nur Mafaza
#### 109092600015

##### 1. gimMonster
#### Kode

```go
package main

import "fmt"

const NMAX = 100

type Monster struct {
	nama string
	HP, attack, defense, speed int
}

func cariMinMax (A [NMAX]Monster, n int) (string, string) {
    maks := 0
    min := 0

    for i := 1; i < n; i++ {
        if A[i].HP > A[maks].HP {
            maks = i
        }
        if A[i].HP < A[min].HP {
            min = i
        }
    }
    return A[maks].nama, A[min].nama
}

func cariMonster(A [NMAX]Monster, n int, x string) {
    ketemu := false

    for i := 0; i < n; i++ {
        if A[i].nama == x {
            fmt.Println(A[i].nama, A[i].HP, A[i].attack, A[i].defense, A[i].speed)
            ketemu = true
            break
        }
    }
    if !ketemu {
        fmt.Println("Monster tidak ditemukan")
    }
}

func main() {
    var A [NMAX]Monster
    var n int
    var x string

    fmt.Scan(&n)

    for i := 0; i < n; i++ {
        fmt.Scan(&A[i].nama, &A[i].HP, &A[i].attack,
            &A[i].defense, &A[i].speed)
    }

    max, min := cariMinMax(A, n)

    fmt.Println(max)
    fmt.Println(min)

    fmt.Scan(&x)
    cariMonster(A, n, x)
}
```
##### output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/teori/13-searching/gimMonster_output.png