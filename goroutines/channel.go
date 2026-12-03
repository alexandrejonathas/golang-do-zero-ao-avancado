package goroutines

import "fmt"


func SetList(list *[]int) {
	for i := 0; i < 100; i++ {
		(*list) = append((*list), i)
	}
}

// Não consegue printar os numeros adicionados a lista porque a go routine não espera que a lista seja populada
func RunSetList() {

	var list []int

	go SetList(&list)

	for _, v := range list {
		fmt.Println(v)
	}

}

// Quando escrevo num channel travo a goroutine até que alguém faça a leitura
func SetListChannel(channel chan int) {
	for i := 0; i < 100; i++ {
		channel <- i
	}
	// Precisamos fechar o channel para evitar erro de deadlock
	close(channel)
}

// Channel é util quando precisamos ler e escrever em goroutines diferentes
/*
Quando usar channel?
quando precisar que goroutines conversem entre si para enviar dados, receber resultados ou sincronizar eventos, 
seguindo a filosofia do Go: "Não se comunique compartilhando memória; compartilhe memória se comunicando".

• Troca de dados segura por padrão: Os channels já são sincronizados internamente. Você não precisa usar sync.Mutex para enviar um dado de uma goroutine para outra sem risco de race condition.
• Transferência clara de posse (Ownership): Quando uma goroutine envia um dado pelo canal, ela "entrega" aquele dado para outra goroutine processar, evitando que duas partes do código alterem a mesma variável ao mesmo tempo.
• Controle de fluxo natural: Um canal sem espaço (unbuffered) faz quem envia esperar até que alguém receba, sincronizando o ritmo de execução automaticamente sem precisar de gambiarras com time.Sleep.

Quando usar na prática

• Coletar resultados de goroutines: Quando você dispara 3 goroutines para consultar 3 APIs diferentes e precisa juntar os retornos delas em um único lugar.
• Distribuir tarefas (Worker Pools): Você cria um canal de "tarefas" onde um produtor joga milhares de itens, e vários workers (goroutines) ficam lendo desse mesmo canal para processar em paralelo.
• Pipelines de processamento: Quando um dado precisa passar por etapas sequenciais concorrentes (ex: Goroutine A lê o arquivo -> envia pelo canal -> Goroutine B valida -> envia por outro canal -> Goroutine C salva no banco).
• Orquestração e Timeouts (select): Quando você precisa esperar o que acontecer primeiro — por exemplo, aguardar a resposta de uma consulta ou abortar se um canal de timeout disparar antes.
• Sinalização de eventos: Avisar outras goroutines que um trabalho acabou ou que o sistema está desligando (fechando o canal com close(ch)).

*/
func RunSetListWithChannel() {
	channel := make(chan int)

	// Adiciona valores em uma goroutine
	go SetListChannel(channel)

	// Lê valores na goroutine principal
	for number := range channel {
		fmt.Println(number)
	}

}