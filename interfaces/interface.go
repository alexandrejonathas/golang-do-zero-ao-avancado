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