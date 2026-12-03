package recuperacao

import (
	"fmt"
	"os"
)

func ReadFile(fileName string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recuperado")
		}
	}()
		
	arquivo, err := os.ReadFile(fileName)
	if err != nil {
		panic("Não foi possível carregar as configs")
	}

	data := string(arquivo)

	fmt.Println(data)
}

func RunRecover(){
	ReadFile("panic/config.txt")
	
	// Com o recover, recuperando o panic, essa linha será executada.
	fmt.Println("Fim da execução")
}