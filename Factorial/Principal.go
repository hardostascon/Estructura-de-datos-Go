package main

import "fmt"

func main() {
	var nfactorial int
	fmt.Print("¿Cuántos números deseas ingresar?: ")
	fmt.Scanln(&nfactorial)

	fmt.Printf("El factorial de %d es %d\n", nfactorial, Factorial(nfactorial))

}
