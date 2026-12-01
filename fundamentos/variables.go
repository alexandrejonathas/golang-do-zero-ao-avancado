package fundamentos

import "fmt"

// Variaveis no go tem tipagem forte
// Uma vez atribuido um tipo a uma variável, não é possível atribuir outro tipo a ela
// Tipos primitivos: int, float64, string, bool
func RunVariables() {
	// Cria uma variável e atribui um valor a ela, essa variável é do tipo int
	var idade int = 30
	// Cria uma variável e atribui um valor a ela, essa variável é do tipo float64
	var salario float64 = 50000.50

	// Cria uma variável e atribui um valor a ela, essa variável é do tipo string, o tipo é inferido pelo compilador
	nome := "John Doe"

	ehCasado := true

	// Imprime a idade, nome e salário no console
	fmt.Println("Olá, "+nome+"!") 
	fmt.Println("Você tem "+fmt.Sprint(idade)+" anos")
	fmt.Println("Seu salário é R$ "+fmt.Sprintf("%.2f", salario)+".")
	fmt.Println("Você é casado? ", ehCasado)
}


// Valores padrão das variáveis
// Quando uma variável é declarada, mas não é inicializada, ela recebe um valor padrão
// Valores padrão: int = 0, float64 = 0.0, string = "", bool = false
func RunVariablesDefaultValues() {
	var idade int
	var salario float64
	var nome string
	var ehCasado bool

	fmt.Println("Idade:", idade)
	fmt.Println("Salário:", salario)
	fmt.Println("Nome:", nome)
	fmt.Println("É casado?", ehCasado)
}