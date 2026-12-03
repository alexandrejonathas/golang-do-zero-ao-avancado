package interfaces

import (
	"fmt"
	"math"
)

type Geometria interface {
	CalcularArea() float64
}

type Retangulo struct {
	largura, altura float64
}

// Implementando interface Geometria
func (r Retangulo) CalcularArea() float64 {
	return r.altura * r.largura
}

type Circulo struct {
	raio float64
}

// Implementando interface Geometria
func (c Circulo) CalcularArea() float64 {
	return math.Pi * c.raio * c.raio
}

// Funções que calculam a area recebendo um objeto
func ExibirAreaRetangulo(retangulo Retangulo) {
	area := retangulo.altura * retangulo.largura
	fmt.Printf("Area retangulo: %0.2f\n", area)
}

func ExibirAreaCirculo(circulo Circulo) {
	area := math.Pi * circulo.raio * circulo.raio
	fmt.Printf("Area circulo: %0.2f\n", area)
}

// Fazendo uso da interface
func ExibirGeometria(g Geometria) {
	area := g.CalcularArea()
	fmt.Printf("Area: %0.2f\n", area)
}


func RunInterfaces() {
	retangulo := Retangulo{
		altura: 5,
		largura: 10,
	}

	ExibirAreaRetangulo(retangulo)

	circulo := Circulo{
		raio: 5,
	}

	ExibirAreaCirculo(circulo)

	fmt.Printf("\n>>> Exibindo area usando interfaces <<<\n")
	fmt.Print("Retangulo ")
	ExibirGeometria(retangulo)

	fmt.Print("Circulo ")
	ExibirGeometria(circulo)	

}

// Interface vazia ou any, é uma interface que não exige nenhum método. Como todo tipo em Go implementa ao menos zero métodos, 
// qualquer valor satisfaz uma interface vazia e pode ser armazenado nela
func RunIterfacesVazias() {

	var valor interface{}

	valor = "Texto"
	fmt.Println(valor)

	valor = 5
	fmt.Println(valor)

	var lista []interface{}

	lista = append(lista, "Ola", 1, true)

	fmt.Println(lista)

	// any alias para interface vazia, presente desde o go 1.18
	lista1 := []any{"José", 42, map[string]any{"casado": true},}
	fmt.Println(lista1...)

	for _, valor := range lista1 {
		if v, ehString := valor.(string); ehString {
			fmt.Println(v + " é string")
		} else {
			fmt.Println(valor)
		}
	}
}