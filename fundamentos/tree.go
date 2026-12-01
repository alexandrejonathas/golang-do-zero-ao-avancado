package fundamentos

import "fmt"

// Desenhar uma arvore de natal em go
// Exemplo de saída:
//    *
//   ***
//  *****
// *******
//    *
//    *

func RunTree() {
	altura := 7

	// Desenhar a parte superior da arvore
	for i := 1; i <= altura; i++ {
		for j := 1; j <= altura-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= (2*i - 1); k++ {
			fmt.Print("*")
		}
		fmt.Println()
	}

	// Desenhar o tronco da arvore
	for i := 1; i <= 2; i++ {
		for j := 1; j <= altura-1; j++ {
			fmt.Print(" ")
		}
		fmt.Println("*")
	}
}