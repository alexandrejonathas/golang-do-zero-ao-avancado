package fundamentos

import (
	"fmt"
	"strconv"
)


func RunTypeCasting() {
	// Type casting é a conversão de um tipo de dado para outro.
	// Em Go, o type casting é feito utilizando a sintaxe: tipo(valor)
	// Exemplo: int32(10) - converte o valor 10 para o tipo int32

	var numeroFloat32 float32 = 10.5
	fmt.Println("Valor de numeroFloat32 antes do type casting:", numeroFloat32)
	floatToInt := int(numeroFloat32) // Convertendo float32 para int
	fmt.Printf("Valor de floatToInt: %d\n", floatToInt)

	fmt.Println("Valor de floatToInt antes do type casting:", floatToInt)
	intToFloat := float32(floatToInt) // Convertendo int para float32
	fmt.Printf("Valor de intToFloat: %f\n", intToFloat)


	// Convertendo string para int
	var numeroString string = "100"
	fmt.Printf("Valor de numero antes de ser convertido é %s e seu tipo é %T\n", numeroString, numeroString)
	stringToInt, _ := strconv.ParseInt(numeroString, 10, 8) // Convertendo string para int
	fmt.Printf("Valor de stringToInt: %d tipo %T\n", stringToInt, stringToInt)

	stringToFloat, _ := strconv.ParseFloat(numeroString, 64) // Convertendo string para float64
	fmt.Printf("Valor de stringToFloat: %0.2f tipo %T\n", stringToFloat, stringToFloat)

}