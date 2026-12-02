package fundamentos

import "fmt"


func RunMaps() {
	fmt.Println(">>> Maps: <<<")

	// Criando um map
	mapa := make(map[string]int)

	// Adicionando elementos ao map
	mapa["um"] = 1
	mapa["dois"] = 2
	mapa["tres"] = 3

	// Acessando elementos do map
	fmt.Println("Valor de 'um':", mapa["um"])
	fmt.Println("Valor de 'dois':", mapa["dois"])
	fmt.Println("Valor de 'tres':", mapa["tres"])

	// Verificando se uma chave existe no map
	if valor, existe := mapa["quatro"]; existe {
		fmt.Println("Valor de 'quatro':", valor)
	} else {
		fmt.Println("'quatro' não existe no map")
	}

	// Percorrendo o map
	fmt.Println("Percorrendo o map:")
	for chave, valor := range mapa {
		fmt.Printf("Chave: %s, Valor: %d\n", chave, valor)
	}

	// Removendo um elemento do map
	delete(mapa, "dois")
	fmt.Println("Após remover 'dois':", mapa)

	// Outra forma de criar um map com valores iniciais
	mapa2 := map[string]int{"quatro": 4, "cinco": 5, "seis": 6,}
	fmt.Println("Mapa 2:", mapa2)

	// Merge de dois maps
	for chave, valor := range mapa2 {
		mapa[chave] = valor
	}
	fmt.Println("Após merge com mapa 2:", mapa)

	// As chaves dos mpas são únicas, então se tentarmos adicionar uma chave existente, o valor será atualizado
	mapa["um"] = 10
	fmt.Println("Após atualizar 'um':", mapa)
}