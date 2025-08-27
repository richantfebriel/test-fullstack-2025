package main

import "fmt"

func factorial(n int) int {
	
	fac := 1
	for i := 2; i <= n; i++ {
		fac *= i
	}
	
	den := 1 << n
	return fac / den
}

func main() {
	n := 4 // contoh klo misalnya param nya 4
	fmt.Printf("f(%d) = %d\n", n, factorial(n))
}
