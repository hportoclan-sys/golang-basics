package main

import (
	"fmt"
	// con un espacio en blanco
	"github.com/golang-basics/variables"
)

func main() {
	fmt.Println("Hello World")  // sin ;
	fmt.Print("Hello Golang\n") // sin salto de linea

	// Llamando a un paquete
	variables.MuestroVariables() // pkg.func()
	variables.RestoVariables()
}
