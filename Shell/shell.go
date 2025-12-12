package main

import "fmt"

func shellSort(arr []int) []int {
	salto := len(arr) / 2
	for salto > 0 {
		for i := salto; i < len(arr); i++ {
			j := i
			for j >= salto {
				if arr[j-salto] <= arr[j] {
					break
				}
				arr[j-salto], arr[j] = arr[j], arr[j-salto]
				j -= salto
			}
		}
		salto /= 2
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
	ordenadoshell := shellSort(registros)
	fmt.Println("Resultado ordenado:", ordenadoshell)

}
