package main

import "fmt"

func SeleccionOredenamiento(arr []int) []int {
	for i := 0; i < len(arr)-1; i++ {
		minIdx := i
		for j := i + 1; j < len(arr); j++ {
			if arr[j] < arr[minIdx] {
				minIdx = j
			}
		}
		arr[i], arr[minIdx] = arr[minIdx], arr[i]
	}
	return arr
}

func RegistroArreglo() {
	var cantidad int
	fmt.Print("¿Cuántos números deseas ingresar?: ")
	fmt.Scanln(&cantidad)

	registros := make([]int, 0)

	for i := 0; i < cantidad; i++ {
		var n int
		fmt.Printf("Ingresa el número %d: ", i+1)
		fmt.Scanln(&n)

		registros = append(registros, n)
	}
	ordenadoSeleccion := SeleccionOredenamiento(registros)
	fmt.Println("Resultado ordenado por Selección:", ordenadoSeleccion)
}
