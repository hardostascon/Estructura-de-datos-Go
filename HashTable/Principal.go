package main

import "fmt"

func main() {
	var tamanno, opcion int
	fmt.Print("¿De que Tamaño quiere generar su tabla Hash?: ")
	fmt.Scanln(&tamanno)
	ht := NuevaTablaHash(tamanno)
	for {
		fmt.Print("¿De que operacion desea Hacer  1: agregar , 2: eliminar , 3: buscar? 4: imprimir  5: salir ")
		fmt.Scanln(&opcion)

		switch opcion {
		case 1:
			var nombre, ciudad string
			var edad int
			fmt.Print("Ingrese el nombre a agregar: ")
			fmt.Scanln(&nombre)
			fmt.Print("Ingrese la edad a agregar: ")
			fmt.Scanln(&edad)
			fmt.Print("Ingrese la ciudad a agregar: ")
			fmt.Scanln(&ciudad)
			ht.AgregarTablaHash("Nombre", nombre)
			ht.AgregarTablaHash("Edad", edad)
			ht.AgregarTablaHash("Ciudad", ciudad)
			fmt.Println("Dato agregado exitosamente.")
		case 2:
			var clave string
			fmt.Print("Ingrese la clave a eliminar (Nombre, Edad, Ciudad): ")
			fmt.Scanln(&clave)
			ht.EliminarTablaHash(clave)
			fmt.Println("Dato eliminado exitosamente.")
		case 3:
			var clave string
			fmt.Print("Ingrese la clave a buscar (Nombre, Edad, Ciudad): ")
			fmt.Scanln(&clave)
			if val, ok := ht.ObtenerTablaHash("nombre"); ok {
				fmt.Println(val)
			} else {
				fmt.Println("Clave no encontrada.")
			}

		case 4:
			var clave string
			fmt.Print("Ingrese la clave a imprimir (Nombre, Edad, Ciudad): ")
			fmt.Scanln(&clave)
			fmt.Println(ht.ObtenerTablaHash(clave))
		case 5:
			fmt.Println("Saliendo del programa.")
			return

		}
	}
}
