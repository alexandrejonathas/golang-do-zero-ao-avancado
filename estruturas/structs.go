package structs

import "fmt"

// Structs são tipos de dados compostos que permitem agrupar diferentes campos em uma única entidade.
// Cada campo em uma struct pode ter um tipo diferente, e as structs são úteis para representar objetos do mundo real ou entidades complexas.

// Em Go, a convenção de nomenclatura para structs é usar PascalCase (também conhecido como UpperCamelCase) para os nomes das structs.
// Isso significa que a primeira letra de cada palavra no nome da struct deve ser maiúscula, e não deve haver espaços ou caracteres especiais.
// Por exemplo, uma struct que representa um endereço poderia ser nomeada como "Endereco", enquanto uma struct que representa uma pessoa poderia ser nomeada como "Pessoa".
// Essa convenção ajuda a tornar o código mais legível e consistente com as práticas recomendadas da linguagem Go.

type Endereco struct {
	Rua    string
	Cidade string
	Estado string
}

// Usar o endereço como ponteiro como definido na struct Pessoa permite que possamos modificar os valores do endereço diretamente, sem precisar criar uma cópia da struct Endereco.
// Isso é recomendado em go?
// Sim, é recomendado usar ponteiros para structs em Go quando você deseja modificar os valores da struct original ou quando a struct é grande e você quer evitar a cópia de dados desnecessária.
type Pessoa struct {
	Nome  string
	Idade int
	Endereco *Endereco
}

func RunStructs() {
	endereco := Endereco {
		Rua:    "Rua das Flores",
		Cidade: "São Paulo",
		Estado: "SP",
	}

	pessoa := Pessoa {
		Nome:  "João",
		Idade: 30,
		Endereco: &endereco,
	}

	fmt.Println("Nome:", pessoa.Nome)
	fmt.Println("Idade:", pessoa.Idade)
	fmt.Println("Endereço:", pessoa.Endereco.Rua, pessoa.Endereco.Cidade, pessoa.Endereco.Estado)

	endereco2 := Endereco{
		Rua:    "Avenida Paulista",
		Cidade: "São Paulo",
		Estado: "SP",
	}

	pessoa2 := NewPessoa("Maria", 25, &endereco2)
	pessoa2.Idade = 40 // Alterando a idade da pessoa2
	pessoa2.Endereco.Rua = "Rua das Acácias" // Alterando a rua do endereço da pessoa2
	pessoa2.Endereco.Cidade = "Rio de Janeiro" // Alterando a cidade do endereço da pessoa2
	pessoa2.Endereco.Estado = "RJ" // Alterando o estado do endereço da pessoa2

	fmt.Println("Nome:", pessoa2.Nome)
	fmt.Println("Idade:", pessoa2.Idade)
	fmt.Println("Endereço:", pessoa2.Endereco.Rua, pessoa2.Endereco.Cidade, pessoa2.Endereco.Estado)
}

// Porque estamos conseguindo alterar os valores do endereço da pessoa2 mesmo sem ser um ponteiro? Me explique?
// Em Go, quando você define uma struct dentro de outra struct (como `Endereco` dentro de `Pessoa`), o campo `Endereco` é armazenado como um valor embutido na struct `Pessoa`. Isso significa que, quando você cria uma instância de `Pessoa`, o campo `Endereco` é uma cópia do valor original.
// No entanto, quando você acessa o campo `Endereco` de uma instância de `Pessoa`, você está acessando a cópia do valor armazenado na struct. Portanto, quando você altera os campos do `Endereco` (como `Rua`, `Cidade` e `Estado`), você está modificando a cópia do valor armazenado na struct `Pessoa`, e não o valor original.
// Isso é diferente de quando você trabalha com ponteiros, onde você estaria modificando o valor original diretamente. No caso das structs embutidas, você está trabalhando com uma cópia do valor, mas ainda assim pode modificar os campos dessa cópia.

func NewPessoa(nome string, idade int, endereco *Endereco) *Pessoa {
	return &Pessoa{
		Nome:     nome,
		Idade:    idade,
		Endereco: endereco,
	}
}