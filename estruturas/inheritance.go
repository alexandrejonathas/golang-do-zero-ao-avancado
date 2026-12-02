package estruturas

import "fmt"

type Automovel struct {
	Modelo string
	Ano int
	Placa string
	Cor string
}

type Carro struct {
	Automovel
	QuantidadeDePortas int
	PotenciaDoMotor string
}

type Moto struct {
	Automovel
	Cilindradas string
}


func NewCarro(automovel Automovel, quantidadeDePortas int, potenciaDoMotor string) *Carro {
	return &Carro{
		Automovel: automovel,
		QuantidadeDePortas: quantidadeDePortas,
		PotenciaDoMotor: potenciaDoMotor,
	}
}

func NewMoto(automovel Automovel, cilindradas string) *Moto {
	return &Moto{
		Automovel: automovel,
		Cilindradas: cilindradas,
	}
}

func RunInheritance() {
	carro := Automovel {
		Modelo: "Fusca",
		Ano: 1970,
		Placa: "XPTO-0001",
		Cor: "Azul",
	}
	fusca := NewCarro(carro, 2, "1.0")
	fmt.Println("Carro:", fusca)
	fmt.Println("Cor_Carro:", fusca.Cor)

	moto := Automovel {
		Modelo: "CG",
		Ano: 2026,
		Cor: "Vermelha",
		Placa: "XPTO-0002",
	}

	cg := NewMoto(moto, "125")
	fmt.Println("Moto:", cg)
	fmt.Println("Placa_Moto:", cg.Placa)
}