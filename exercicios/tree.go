package exercicios

import (
	"fmt"

	"github.com/fatih/color"
)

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

	copa := color.New(color.FgGreen)
	tronco := color.New(color.FgRed)
	// Desenhar a parte superior da arvore
	for i := 1; i <= altura; i++ {
		for j := 1; j <= altura-i; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= (2*i - 1); k++ {
			copa.Print("*")
		}
		fmt.Println()
	}

	// Desenhar o tronco da arvore
	for i := 1; i <= 2; i++ {
		for j := 1; j <= altura-1; j++ {
			fmt.Print(" ")
		}
		tronco.Println("*")
	}
}