package fundamentos

import "fmt"

// Funções com parâmetros e retorno
func Soma(a int, b int) int {
	return a + b
}

func Subtracao(a int, b int) int {
	return a - b
}

func Multiplicacao(a int, b int) int {
	return a * b
}

// Funções com múltiplos retornos
func Divisao(a int, b int) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("Divisão por zero não é permitida")
	}
	return float64(a) / float64(b), nil
}

// Funções sem retorno
func ImprimirMensagem(mensagem string) {
	fmt.Println(mensagem)
}

// Funções anônimas
func RunFuncoesAnonimas() {
	soma := func(a int, b int) int {
		return a + b
	}

	resultado := soma(10, 5)
	fmt.Println("Resultado da soma (função anônima):", resultado)
}

// Funções variádicas
func SomaVariadica(numeros ...int) int {
	soma := 0
	for _, numero := range numeros {
		soma += numero
	}
	return soma
}

// Funções recursivas
func Fatorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * Fatorial(n-1)
}

// Funções de ordem superior
func ExecutarOperacao(a int, b int, operacao func(int, int) int) int {
	return operacao(a, b)
}

// Funções anônimas como argumentos
func RunFuncoesAnonimasComoArgumentos() {
	resultado := ExecutarOperacao(10, 5, func(a int, b int) int {
		return a + b
	})
	fmt.Println("Resultado da operação (função anônima como argumento):", resultado)
}

// Funções com retornos nomeados
func DivisaoNomeada(a int, b int) (resultado float64, err error) {
	if b == 0 {
		err = fmt.Errorf("Divisão por zero não é permitida")
		return
	}
	resultado = float64(a) / float64(b)
	return
}
