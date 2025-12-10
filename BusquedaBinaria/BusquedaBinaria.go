package main

import (
	"fmt"
	"sort"
)

func BusquedaBinaria() {

	var cantidad, numeroabuscar, fin int
	var inicio = 0

	fmt.Print("¿Cuántos números deseas ingresar?: ")
	fmt.Scanln(&cantidad)

	// Creamos el slice con el tamaño exacto o usamos append
	numeros := make([]int, 0) // Slice vacío

	for i := 0; i < cantidad; i++ {
		var n int
		fmt.Printf("Ingresa el número %d: ", i+1)
		fmt.Scanln(&n)

		// Ingresamos el dato al slice
		numeros = append(numeros, n)
	}

	sort.Ints(numeros)
	fin = len(numeros) - 1

	fmt.Println("Array ordenado:", numeros)

	fmt.Print("¿Que numero deseas buscar?: ")
	fmt.Scanln(&numeroabuscar)

	for inicio <= fin {
		var medio = (inicio + fin) / 2
		if numeros[medio] == numeroabuscar {
			fmt.Printf("El número %d se encuentra en la posición %d del array ordenado.\n", numeroabuscar, medio)
			break
		} else if numeroabuscar < numeros[int(medio)] {
			fin = medio - 1
		} else {
			inicio = medio + 1
		}

	}
}
