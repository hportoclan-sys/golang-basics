package variables // la carpeta donde estoy parado

import "fmt" // Variables globales

var mensajeGlobal = "global"

func MuestroVariables() {
	// Variables: camelCase
	var nombre string // con min valor "" asuignar despues / en codigo grande
	var edad int = 25 // tipo valor control total del tipo
	// Inferencia de tipo
	var ciudad = "La Paz" // reduce el codigo repetitivo

	// Declaracion corta (Solo dentro de funciones)
	pais := "Bolivia" // Declara e inicializa automaticamente

	// Declaracion multiple
	var a, b, c int // 0 0 0
	x, y := 10, 20  // (Solo dentro de funciones)

	fmt.Println(nombre, edad, ciudad, pais, a, b, c, x, y)

	// Declaracion en bloque
	// var (
	// 	nombre string = "Ana"
	// 	edad   int    = 30
	// 	// Mejor organizacion // usado configuraciones y variables globales
	// )

	// Variables con valores Zero por defecto
	var activo bool         // false
	var number int          // 0
	var numberFloat float32 // 0.0
	// Evita variables basuras como en C
	// Codigo mas seguro
	// No es necesario inicializar todo manualmente

	// Variables no usadas
	// _, resultado := function()

	// Constantes
	const PI = 3.14 // inmutables / Mejor rendimiento en mejores casos

	fmt.Println(activo, number, numberFloat, PI)

	// Variables que no se van a usa
	// _ := "Hugo"

	nombreUsuario := "Hugo"
	totalVentas := 100
	isActive := true
	// PascalCase (exportadas)
	// NombreUsuario2 = "pepe" // publica accesible desde otros paquetes

	fmt.Println(nombreUsuario, totalVentas, isActive)
	fmt.Println(mensajeGlobal)
	// Estandar de los errores
	// resultado, err := hacerAlgo() // convencion fuerte
}
