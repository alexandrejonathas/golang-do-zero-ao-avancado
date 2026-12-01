package fundamentos

import "fmt"

func RunConditionalStatements() {
	// Estruturas condicionais em Go são utilizadas para tomar decisões com base em condições.
	// A estrutura condicional mais comum é o if-else.

	//exemplo if
	var numero int = 10

	if numero > 0 {
		fmt.Printf("O número %d é positivo\n", numero)
	}

	// Exemplo if-else
	var idade int = 17
	var maiorDeIdade bool = idade >= 18

	if maiorDeIdade {
		fmt.Println("Você é maior de idade.")
	} else {
		fmt.Println("Você não é maior de idade.")
	}

	// Exemplo if else if
	var nota float64 = 7.5

	if nota >= 9 {
		fmt.Println("Excelente!")
	} else if nota >= 7 {
		fmt.Println("Bom!")
	} else if nota >= 5 {
		fmt.Println("Regular!")
	} else {
		fmt.Println("Insuficiente!")
	}

	var salario float64 = 1000.0
	var salarioMaisBonus float64
	if salario <= 1000 {
		salarioMaisBonus = salario + 100.0
	}

	fmt.Printf("Salário com bônus: %.2f\n", salarioMaisBonus)

	// Exemplo switch
	var diaDaSemana int = 3

	switch diaDaSemana {
	case 1:
		fmt.Println("Domingo")
	case 2:
		fmt.Println("Segunda-feira")
	case 3:
		fmt.Println("Terça-feira")
	case 4:
		fmt.Println("Quarta-feira")
	case 5:
		fmt.Println("Quinta-feira")
	case 6:
		fmt.Println("Sexta-feira")
	case 7:
		fmt.Println("Sábado")
	default:
		fmt.Println("Dia inválido")
	}

	// Exemplo switch com múltiplos casos
	var letra string = "A"

	switch letra {
	case "A", "E", "I", "O", "U":
		fmt.Println("Vogal")
	default:
		fmt.Println("Consoante")
	}

	// Exemplo switch com expressão
	var numero2 int = 15

	switch {
	case numero2 < 0:
		fmt.Println("Número negativo")
	case numero2 == 0:
		fmt.Println("Número zero")
	default:
		fmt.Println("Número positivo")
	}

	// Exemplo switch com tipo
	var valor interface{} = 3.14

	switch v := valor.(type) {
	case int:
		fmt.Printf("O valor é um inteiro: %d\n", v)
	case float64:
		fmt.Printf("O valor é um float64: %0.2f\n", v)
	case string:
		fmt.Printf("O valor é uma string: %s\n", v)
	default:
		fmt.Println("Tipo desconhecido")
	}

	// Exemplo switch com fallthrough
	var numero3 int = 1

	switch numero3 {
	case 1:
		fmt.Println("Número 1")
		fallthrough
	case 2:
		fmt.Println("Número 2")
	case 3:
		fmt.Println("Número 3")
	default:
		fmt.Println("Outro número")
	}
}