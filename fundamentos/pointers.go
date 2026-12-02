package fundamentos

import "fmt"

func RunPointers() {
	var x *int = new(int) // Declarando um inteiro
	*x = 10 // Atribuindo valor ao inteiro apontado por x

	y := &x // y é um ponteiro para x, armazenando o endereço de memória de x
	**y = 20 // Alterando o valor do inteiro através do ponteiro y

	fmt.Println("Valor de x:", *x) // Acessando o valor apontado por x
	fmt.Println("Endereço de memória de x:", x) // Acessando o endereço de memória de x
	fmt.Println("Endereço de memória de y:", *y) // Acessando o endereço de memória de y

	c := 8
	d := &c // d é um ponteiro para c, armazenando o endereço de memória de c

	// Alterando o valor de c através do ponteiro d
	*d = 15

	fmt.Println("Valor de c:", c) // Acessando o valor de c
	fmt.Println("Endereço de memória de c:", &c) // Acessando o endereço de memória de c
	fmt.Println("Endereço de memória de d:", d) // Acessando o endereço de memória de d

	a := 5
	b := a

	b = 10

	fmt.Println("Valor de a:", a) // a não é alterado, pois b é uma cópia de a
	fmt.Println("Valor de b:", b)
	fmt.Println("Endereço de memória de a:", &a) // Acessando o endereço de memória de a
	fmt.Println("Endereço de memória de b:", &b) // Acessando o endereço de memória de b

}