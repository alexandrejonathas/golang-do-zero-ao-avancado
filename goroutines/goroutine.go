package goroutines

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

/*
Diferença entre concorrencia e paralelismo
Concorrência significa lidar com várias tarefas ao mesmo tempo (alternando entre elas),
enquanto o paralelismo significa executar várias tarefas exatamente ao mesmo tempo
*/

func ShowMessage(message string) {
	fmt.Println(message)
}

/*
Uma goroutine é uma unidade de execução leve e independente gerenciada pelo próprio runtime da linguagem Go, 
funcionando na prática como uma "thread virtual" muito mais barata e rápida que as threads tradicionais do sistema operacional.
*/

func RunGoRoutines() {
	for i := 0; i < 10000; i++ {
		go ShowMessage(strconv.Itoa(i))
	}

	// Prende a thread em execução para dar mais tempo para que as goroutines possam ser executadas
	time.Sleep(time.Duration(time.Hour.Seconds() * 5))
}

func CallDatabase(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(1 * time.Second)
	ShowMessage("Conectando ao banco de dados")
}

func CallAPI(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(4 * time.Second)
	ShowMessage("Chamando API de produtos")
}

func CallInternalProcess(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(3 * time.Second)
	ShowMessage("Realizando processo interno")
}

// Usar sync.WaitGroup para fazer o programa esperar até que o grupo de goroutines termine sua execução
func RunGoRoutinesWaitGroup() {
	var wg sync.WaitGroup
	
	wg.Add(1)
	go CallDatabase(&wg)

	wg.Add(1)
	go CallAPI(&wg)

	wg.Add(1)
	go CallInternalProcess(&wg)

	wg.Wait()
}



