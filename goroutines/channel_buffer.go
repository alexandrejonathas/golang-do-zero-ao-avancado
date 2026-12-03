package goroutines

import (
	"fmt"
	"time"
)

// Se eu quero definir que o channel é apenas de escrita ou leitura devo definir na assinatura do método
// Ao lado da palavra reservada chan o simbolo <-
// Escrita chan<-
// Leitura <-chan
func SetListChannelBuffer(channel chan<- int) {
	for i := 0; i < 100; i++ {
		channel <- i
		fmt.Println("enviando:", i)
	}
	// Precisamos fechar o channel para evitar erro de deadlock
	close(channel)
}

func RunSetListWithChannelBuffer() {
	// Ao defenir um tamanho, criamos um channel bufferizado
	// Nesse exemplo, o tamanho do buffer é 100, então ele vai esperar encher pra poder começar a enviar
	channel := make(chan int, 100) 

	// Adiciona valores em uma goroutine
	go SetListChannelBuffer(channel)

	// Lê valores na goroutine principal
	for number := range channel {
		fmt.Println("recebendo:", number)
		time.Sleep(1 * time.Second)
	}

}