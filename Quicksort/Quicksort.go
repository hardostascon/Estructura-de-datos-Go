package main

import "fmt"

func OrdenamientoQuickSort(arr []int) []int {

	if len(arr) <= 1 {
		return arr
	}

	pivote := arr[len(arr)-1]
	menores := []int{}
	mayores := []int{}

	for i := 0; i < len(arr)-1; i++ {
		if arr[i] < pivote {
			menores = append(menores, arr[i])
		} else {
			mayores = append(mayores, arr[i])
		}
	}
	menores = OrdenamientoQuickSort(menores)
	mayores = OrdenamientoQuickSort(mayores)

	return append(append(menores, pivote), mayores...)

}

func registroArreglo() {
	var cantidad int
	fmt.Print("¿Cuántos números deseas ingresar?: ")
	fmt.Scanln(&cantidad)

	registros := make([]int, 0)

	for i := 0; i < cantidad; i++ {
		var n int
		fmt.Printf("Ingresa el número %d: ", i+1)
		fmt.Scanln(&n)

		// Ingresamos el dato al slice
		registros = append(registros, n)
	}

	ordenado := OrdenamientoQuickSort(registros)

	fmt.Println("Resultado ordenado:", ordenado)
}
