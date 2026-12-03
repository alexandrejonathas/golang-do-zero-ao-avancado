package generics

import "fmt"

// Revertendo uma lista sem usar generics, dessa maneira só é possivel executar a lógica para o tipo int, não conseguimos passar um slice de string.
func reverse(slice []int) []int {
	lenght := len(slice)

	newSlice := make([]int, lenght)

	index := 0
	for i:=(lenght-1); i >= 0; i-- {
		newSlice[index] = slice[i]
		index++
	}

	return newSlice
}

// Trabalhando com constraints, isso facilita a leitura do código quando existe um número muito grande de tipos
// Na prática, uma constraint é uma interface que limita os tipos permitidos e indica quais operações ou métodos estão disponíveis
type MeuTipo interface {
	int | string
}

// Função que recebe e devolve um tipo generico para reaproveitar a lógica de reversão de um slice
func reverseGeneric[T MeuTipo](slice []T) []T {
	lenght := len(slice)

	newSlice := make([]T, lenght)

	index := 0
	for i:=(lenght-1); i >= 0; i-- {
		newSlice[index] = slice[i]
		index++
	}

	return newSlice
}

func RunGenerics() {
	sliceNumero := []int{1,2,3,4,5}
	sliceReverse := reverse(sliceNumero)
	fmt.Println(sliceReverse)

	sliceTexto := []string{"a", "b", "c", "d"}
	reverseG1 := reverseGeneric(sliceTexto)
	fmt.Println("Revertendo slice de texto: ", reverseG1)

	reverseG2 := reverseGeneric(sliceNumero)
	fmt.Println("Revertendo slice de numero: ", reverseG2)
}