package fundamentos

import "fmt"


func RunLists() {
	// Criando uma lista de inteiros
	lista := []int{1, 2, 3, 4, 5}

	// Iterando sobre a lista usando for
	for i := 0; i < len(lista); i++ {
		fmt.Println("for_index:", i, "valor:", lista[i])
	}

	for index, valor := range lista {
		fmt.Println("for_range_index:", index, "valor:", valor)
	}

	// Adicionando elementos à lista
	lista = append(lista, 6, 7, 8)
	fmt.Println("Lista após adicionar elementos:", lista)

	listaDeStrings := []string{"golang", "python", "java", "c++"}
	listaDeStrings = append(listaDeStrings, "ruby", "c#")
	fmt.Println("Lista de strings:", listaDeStrings)

	// Removendo c++
	listaDeStrings = append(listaDeStrings[:3], listaDeStrings[4:]...)
	fmt.Println("Lista de strings após remover c++:", listaDeStrings)

	// Criando listas sem tamanho definido
	listaSemTamanho := make([]int, 0) // Lista de inteiros vazia
	fmt.Printf("Lista sem tamanho definido: %v, tipo: %T\n", listaSemTamanho, listaSemTamanho)

	appendLista := append(listaSemTamanho, 10, 8, 9, 10)
	fmt.Printf("Lista após adicionar elementos: %v, tipo: %T\n", appendLista, appendLista)

	soma := 0
	for _, valor := range appendLista {
		soma += valor
	}
	fmt.Println("Media dos valores da lista:", float64(soma)/float64(len(appendLista)))


	// Trabalhando com sublistas (slices) por checagem de valor
	listaOriginal := []int{2, 9, 10 , 4, 5, 6, 7, 8, 1, 3}
	subLista := make([]int, 0) // Criando uma sublista com tamanho 5

	for _, valor := range(listaOriginal) {
		if valor < 5 {
			subLista = append(subLista, valor)
		}
	}
	fmt.Println("Sublista:", subLista)

	// Criando sublistas (slices) por índice
	subLista2 := listaOriginal[2:5] // Criando uma sublista com os elementos do índice 2 ao 4
	fmt.Println("Sublista2:", subLista2)

	// Criando sublistas (slices) por índice
	subLista3 := listaOriginal[3:7] // Criando uma sublista com os elementos do índice 3 ao 6
	fmt.Println("Sublista3:", subLista3)

	// Removendo elementos da lista (removendo o elemento no índice 2)
	// Em Go, as listas (ou slices) são estruturas de dados dinâmicas que podem crescer e encolher conforme necessário. 
	// Para remover um elemento de uma lista, podemos usar a função `append` junto com a sintaxe de slicing.
	// A sintaxe `lista[:2]` cria um novo slice contendo os elementos da lista original do índice 0 até o índice 1 (excluindo o índice 2).
	// A sintaxe `lista[3:]` cria um novo slice contendo os elementos da lista original a partir do índice 3 até o final da lista.
	// Ao usar `append(lista[:2], lista[3:]...)`, estamos criando um novo slice que contém os elementos antes do índice 2 e os elementos após o índice 2, efetivamente removendo o elemento no índice 2.
	fmt.Println("lista[:2] =>", lista[:2])
	fmt.Println("lista[3:] =>", lista[3:])
	lista = append(lista[:2], lista[3:]...)
	fmt.Println("Lista após remover o elemento no índice 2:", lista)


}