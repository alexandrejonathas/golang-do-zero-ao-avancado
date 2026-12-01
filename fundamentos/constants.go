package fundamentos

import "fmt"

func RunConstants() {
	// Constantes são valores que não podem ser alterados durante a execução do programa
	// Constantes são declaradas com a palavra-chave const
	const pi float64 = 3.14159
	const nome string = "John Doe"
	const idade int = 30

	fmt.Println("Valor da constante pi:", pi)
	fmt.Println("Nome:", nome)
	fmt.Println("Idade:", idade)

	// Calcular o raio de um círculo e a área usando a constante pi
	var raio float64 = 5.0
	area := pi * raio * raio

	fmt.Println("Raio:", raio)
	fmt.Println("Área do círculo:", area)
}