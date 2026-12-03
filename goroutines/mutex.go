package goroutines

import (
	"fmt"
	"sync"
	"time"
)

func ChangeNumber(a *int, b int) {
	*a = b
}

// Não temos garantia de que o número printado seja o último da execução do laço
func RunChangeNumber() {

	i := 0
	for x := 0; x <= 500; x++ {
		go ChangeNumber(&i, x)
	}

	time.Sleep(1 * time.Second)
	fmt.Println(i)
}

// Por que usar o Mutex?

/*
Quando várias goroutines tentam alterar um mesmo dado simultaneamente sem coordenação, 
ocorre uma condição de corrida (race condition).

Por exemplo, se duas goroutines tentarem somar 1 a um contador que vale 0 ao mesmo tempo:

1. Ambas leem o valor 0.
2. Ambas somam 1.
3. Ambas gravam 1 de volta na memória.

O resultado final será 1 em vez de 2 — uma atualização foi perdida. Além de gerar cálculos errados, 
acessar estruturas como maps do Go concorrentemente sem proteção faz o programa quebrar imediatamente com um erro fatal.

*/

// Quando devo usar Mutex?
/*
quando múltiplas goroutines precisam ler ou modificar a mesma variável na memória ao mesmo tempo, 
garantindo que apenas uma goroutine acesse aquele dado por vez.


• Acesso a estruturas compartilhadas: Quando você tem um map, uma slice ou uma struct em memória sendo alterada por várias requisições ou workers simultâneos (como um cache em memória).
• Operações não atômicas: Quando uma operação exige ler um valor, tomar uma decisão e gravar um novo valor (ex: verificar o saldo de uma conta bancária antes de debitar).
• Proteção de estado interno: Quando você cria um tipo/objeto que pode ser chamado de forma concorrente por outras partes do código.

Como funciona na prática

O Mutex funciona como a chave de um banheiro de uso único: quem chega primeiro tranca a porta (Lock()), usa, 
e destranca ao sair (Unlock()). Quem chegar enquanto estiver trancado fica esperando na fila.

*/

func RunChangeNumberWithMutex() {
	var wg sync.WaitGroup
	var m sync.Mutex
	
	i := 0
	for x := 0; x < 1000; x++ {
		wg.Add(1)
		go func(wg *sync.WaitGroup) {
			defer wg.Done()
			m.Lock()
			i++
			m.Unlock()
		}(&wg)
	}

	wg.Wait()
	fmt.Println("Mutex:",i)
}

