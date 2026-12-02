package estruturas

import (
	"fmt"
	"time"
)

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
	DataNascimento time.Time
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
		DataNascimento: time.Date(1984, 3, 3, 0, 0, 0, 0, time.UTC),
		Endereco: &endereco,
	}

	fmt.Println("Nome:", pessoa.Nome)
	fmt.Println("Data de Nascimento:", pessoa.DataNascimento.Format("02/01/2006"))
	fmt.Println("Idade em 2026:", pessoa.CalcularIdadeEmAno())
	fmt.Println("Endereço:", pessoa.Endereco.Rua, pessoa.Endereco.Cidade, pessoa.Endereco.Estado)

	endereco2 := Endereco{
		Rua:    "Avenida Paulista",
		Cidade: "São Paulo",
		Estado: "SP",
	}

	pessoa2 := NewPessoa("Maria", time.Date(1999, 7, 15, 0, 0, 0, 0, time.UTC), &endereco2)
	pessoa2.Endereco.Rua = "Rua das Acácias" // Alterando a rua do endereço da pessoa2
	pessoa2.Endereco.Cidade = "Rio de Janeiro" // Alterando a cidade do endereço da pessoa2
	pessoa2.Endereco.Estado = "RJ" // Alterando o estado do endereço da pessoa2

	fmt.Println("Nome:", pessoa2.Nome)
	fmt.Println("Data de Nascimento:", pessoa2.DataNascimento.Format("02/01/2006"))
	fmt.Println("Idade em 2026:", pessoa2.CalcularIdadeEmAno())
	fmt.Println("Endereço:", pessoa2.Endereco.Rua, pessoa2.Endereco.Cidade, pessoa2.Endereco.Estado)
}

// Porque estamos conseguindo alterar os valores do endereço da pessoa2 mesmo sem ser um ponteiro? Me explique?
// Em Go, quando você define uma struct dentro de outra struct (como `Endereco` dentro de `Pessoa`), o campo `Endereco` é armazenado como um valor embutido na struct `Pessoa`. Isso significa que, quando você cria uma instância de `Pessoa`, o campo `Endereco` é uma cópia do valor original.
// No entanto, quando você acessa o campo `Endereco` de uma instância de `Pessoa`, você está acessando a cópia do valor armazenado na struct. Portanto, quando você altera os campos do `Endereco` (como `Rua`, `Cidade` e `Estado`), você está modificando a cópia do valor armazenado na struct `Pessoa`, e não o valor original.
// Isso é diferente de quando você trabalha com ponteiros, onde você estaria modificando o valor original diretamente. No caso das structs embutidas, você está trabalhando com uma cópia do valor, mas ainda assim pode modificar os campos dessa cópia.

func NewPessoa(nome string, dataNascimento time.Time, endereco *Endereco) *Pessoa {
	return &Pessoa{
		Nome:     nome,
		DataNascimento: dataNascimento,
		Endereco: endereco,
	}
}

// Método da estrutura Pessoa
func (p *Pessoa) CalcularIdadeEmAno() int {
	idade := time.Now().Year() - p.DataNascimento.Year()
	if idade < 0 {
		return 0
	}
	return idade
}