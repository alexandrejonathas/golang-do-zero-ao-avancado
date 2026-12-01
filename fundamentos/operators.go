package fundamentos

import (
	"fmt"
	"reflect"
)

func RunOperators() {
	// Operadores aritméticos
	fmt.Println(">>> Operadores Aritméticos: <<<\n")
	soma := 10 + 5
	subtracao := 10 - 5
	multiplicacao := 10 * 5
	divisao := 10 / 5
	modulo := 10 % 3

	fmt.Println("Tipo do módulo:", reflect.TypeOf(modulo))
	fmt.Println("Soma:", soma)
	fmt.Println("Subtração:", subtracao)
	fmt.Println("Multiplicação:", multiplicacao)
	fmt.Println("Divisão:", divisao)
	fmt.Println("Módulo:", modulo)

	fmt.Println("\n>>> Operadores de Atribuição: <<<\n")

	// Operadores de atribuição
	var idade int = 30
	idade += 5 // idade = idade + 5
	fmt.Println("Idade após incremento:", idade)

	fmt.Println("\n>>> Operadores de Comparação: <<<\n")

	// Operadores de comparação
	maiorQue := idade > 30
	menorQue := idade < 30
	igual := idade == 30

	fmt.Println("Maior que 30?", maiorQue)
	fmt.Println("Menor que 30?", menorQue)
	fmt.Println("Igual a 30?", igual)

	fmt.Println("\n>>> Operadores Lógicos: <<<\n")

	// Operadores lógicos
	ehMaiorDeIdade := idade >= 18
	temCarteiraDeMotorista := true

	podeDirigir := ehMaiorDeIdade && temCarteiraDeMotorista
	fmt.Println("Pode dirigir?", podeDirigir)

	podeVotar := ehMaiorDeIdade || temCarteiraDeMotorista
	fmt.Println("Pode votar?", podeVotar)

	naoPodeVotar := !ehMaiorDeIdade
	fmt.Println("Não pode votar?", naoPodeVotar)
}