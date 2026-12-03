package main

import (
	"fmt"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/goroutines"
)

// Funções init são executadas antes da função main
func init() {
	fmt.Println("Iniciando o programa...")
}

func end() {
	fmt.Println("Finalizando o programa...")
}

func main() {
	defer end() // Garantindo que a função end seja chamada ao final do main
	/*
	fundamentos.RunVariables()

	fmt.Printf("\n>>> Valor padrão das variáveis: <<<\n")
	fundamentos.RunVariablesDefaultValues()

	fmt.Printf(">>> Operadores: <<<\n")
	fundamentos.RunOperators()

	fmt.Printf("\n>>> Constantes: <<<\n")
	fundamentos.RunConstants()

	fmt.Printf("\n>>> Tamanho dos números: <<<\n")
	fundamentos.RunSizeOfNumbers()

	fmt.Printf("\n>>> Type Casting: <<<\n")
	fundamentos.RunTypeCasting()

	fmt.Printf("\n>>> Estruturas condicionais: <<<\n")
	fundamentos.RunConditionalStatements()

	fmt.Printf("\n>>> Loops: <<<\n")
	fundamentos.RunLoops()
	
	fmt.Printf("\n>>> Listas: <<<\n")
	fundamentos.RunLists()
	
	fmt.Printf("\n>>> Arrays vs Slices: <<<\n")
	fundamentos.RunArrayVsSlices()
	
	fmt.Printf("\n>>> Maps: <<<\n")
	fundamentos.RunMaps()
	

	fmt.Printf("\n>>> Funções: <<<\n")
	resultadoSoma := fundamentos.Soma(10, 5)
	fmt.Println("Resultado da soma:", resultadoSoma)

	resultadoSubtracao := fundamentos.Subtracao(10, 5)
	fmt.Println("Resultado da subtração:", resultadoSubtracao)

	resultadoMultiplicacao := fundamentos.Multiplicacao(10, 5)
	fmt.Println("Resultado da multiplicação:", resultadoMultiplicacao)

	resultadoDivisao, err := fundamentos.Divisao(10, 0)
	if err != nil {
		fmt.Println("Erro na divisão:", err)
	} else {
		fmt.Println("Resultado da divisão:", resultadoDivisao)
	}

	divisaoSegura, err := fundamentos.Divisao(10, 2)
	if err != nil {
		fmt.Println("Erro na divisão:", err)
	} else {
		fmt.Println("Resultado da divisão segura:", divisaoSegura)
	}
	

	fundamentos.ImprimirMensagem("Esta é uma mensagem de teste.")

	fundamentos.RunFuncoesAnonimas()

	resultadoSomaVariadica := fundamentos.SomaVariadica(1, 2, 3, 4, 5)
	fmt.Println("Resultado da soma variádica:", resultadoSomaVariadica)

	resultadoFatorial := fundamentos.Fatorial(5)
	fmt.Println("Resultado do fatorial:", resultadoFatorial)

	resultadoOperacao := fundamentos.ExecutarOperacao(10, 5, fundamentos.Soma)
	fmt.Println("Resultado da operação (soma):", resultadoOperacao)

	resultadoOperacaoSubtracao := fundamentos.ExecutarOperacao(10, 5, fundamentos.Subtracao)
	fmt.Println("Resultado da operação (subtração):", resultadoOperacaoSubtracao)

	resultadoOperacaoMultiplicacao := fundamentos.ExecutarOperacao(10, 5, fundamentos.Multiplicacao)
	fmt.Println("Resultado da operação (multiplicação):", resultadoOperacaoMultiplicacao)

	fundamentos.RunFuncoesAnonimasComoArgumentos()

	resultadoDivisaoNomeada, err := fundamentos.DivisaoNomeada(10, 2)
	if err != nil {
		fmt.Println("Erro na divisão:", err)
	} else {
		fmt.Println("Resultado da divisão nomeada:", resultadoDivisaoNomeada)
	}
	
	fmt.Printf("\n>>> Ponteiros: <<<\n")
	fundamentos.RunPointers()
	
	fmt.Printf("\n>>> Estruturas: <<<\n")
	estruturas.RunStructs()
	
	fmt.Printf("\n>>> Herança <<<\n")
	estruturas.RunInheritance()
	
	fmt.Printf("\n>>> Exercicios <<<\n")
	exercicios.RunMarket()
	
	fmt.Printf("\n>>> Interfaces <<<\n")
	interfaces.RunInterfaces()
	fmt.Printf("\n>>> Interface Vazia <<<\n")
	interfaces.RunIterfacesVazias()
	
	fmt.Printf("\n>>> Generics <<<\n")
	generics.RunGenerics()
	
	fmt.Printf("\n>>> Panic <<<\n")
	panico.RunPanic()
	
	fmt.Printf("\n>>> Recover <<<\n")
	recuperacao.RunRecover()
	
	fmt.Printf("\n>>> Estruturas de repetição: <<<\n")
	exercicios.RunTree()
	
	fmt.Printf("\n>>> GoRoutines <<<\n")
	//goroutines.RunGoRoutines()
	//goroutines.RunGoRoutinesWaitGroup()
	goroutines.RunChangeNumber()
	goroutines.RunChangeNumberWithMutex()
	*/

	fmt.Printf("\n>>> Channel <<<\n")
	//goroutines.RunSetList()
	goroutines.RunSetListWithChannelBuffer()
}