package panico

import (
	"fmt"
	"os"
)

func ReadFile(fileName string) {
	_, err := os.ReadFile(fileName)
	if err != nil {
		panic("Não foi possível carregar as configs")
	}
}

func RunPanic() {
	ReadFile("panic/config1.txt")
	
	// Essa linha não é executada, o panic mata o programa na linha em que foi chamado.
	fmt.Println("Fim da execução")
}