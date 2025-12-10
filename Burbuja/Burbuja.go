package main

import "fmt"

func Burbuja(arr []int) []int {
	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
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
	ordenado := Burbuja(registros)
	fmt.Println("Resultado ordenado:", ordenado)

}
