package fundamentos

import "fmt"

/*
	int8 - 8 bits signed integer
	int16 - 16 bits signed integer
	int32 - 32 bits signed integer
	int64 - 64 bits signed integer

	uint8 - 8 bits unsigned integer
	uint16 - 16 bits unsigned integer
	uint32 - 32 bits unsigned integer
	uint64 - 64 bits unsigned integer

	float32 - 32 bits floating point number
	float64 - 64 bits floating point number
*/

func RunSizeOfNumbers() {

	// Tamanho em bits de cada tipo de número em Go.
	fmt.Printf("Tamanho de int8: %d bits\n", 8)
	fmt.Printf("Tamanho de int16: %d bits\n", 16)
	fmt.Printf("Tamanho de int32: %d bits\n", 32)
	fmt.Printf("Tamanho de int64: %d bits\n", 64)

	fmt.Printf("Tamanho de uint8: %d bits\n", 8)
	fmt.Printf("Tamanho de uint16: %d bits\n", 16)
	fmt.Printf("Tamanho de uint32: %d bits\n", 32)
	fmt.Printf("Tamanho de uint64: %d bits\n", 64)

	fmt.Printf("Tamanho de float32: %d bits\n", 32)
	fmt.Printf("Tamanho de float64: %d bits\n", 64)

	// Agora vamos imprimir o valor minimo e máximo de cada tipo de número em Go.
	fmt.Printf("\nValores de int8: min(%d) max(%d)\n", -128, 127)
	fmt.Printf("Valores de int16: min(%d) max(%d)\n", -32768, 32767)
	fmt.Printf("Valores de int32: min(%d) max(%d)\n", -2147483648, 2147483647)
	fmt.Printf("Valores de int64: min(%d) max(%d)\n", -9223372036854775808, 9223372036854775807)
	fmt.Printf("Valores float32: min(%e) max(%e)\n", -3.40282346638528859811704183484516925440e+38, 3.40282346638528859811704183484516925440e+38)
	fmt.Printf("Valores float64: min(%e) max(%e)\n", -1.79769313486231570814527155003632849029e+308, 1.79769313486231570814527155003632849029e+308)

	// O tipo int8 aceita valores de -128 a 127.
	var numeroInt8 int8 = 127
	fmt.Printf("\nValor de numeroInt8: %d\n", numeroInt8)
	fmt.Printf("Tamanho de numeroInt8: %d bits\n", 8)
	
	// O tipo uint8 aceita valores de 0 a 255
	var numero uint8 = 255
	fmt.Printf("\nValor de numero: %d\n", numero)
	fmt.Printf("Tamanho de numero: %d bits\n", 8)
}

