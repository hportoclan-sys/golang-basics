package variables

import (
	"fmt"
	"time"
)

var Nombre string
var Estado bool
var Sueldo float32
var Fecha time.Time

// Publica: Mayusculas visto fuera delpaquete
func RestoVariables() {
	var nombre string = "Hugo"
	Nombre = "Andres"
	Estado = true
	Sueldo = 3.333
	Fecha = time.Now()
	fmt.Println(Nombre, Estado, Sueldo, Fecha)
	fmt.Println(nombre)

}
