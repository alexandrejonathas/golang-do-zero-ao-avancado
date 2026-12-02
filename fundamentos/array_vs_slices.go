package fundamentos

import "fmt"

// Arrays são mais performáticos, mas slices são mais flexíveis e fáceis de usar.
// Slices são construídos sobre arrays, permitindo que você trabalhe com uma parte de um array ou crie novos slices dinamicamente.
func RunArrayVsSlices() {
	// Arrays têm tamanho fixo, enquanto slices podem crescer dinamicamente
	arrayNumeros := [5]int{1, 2, 3, 4, 5}

	fmt.Println("Array de números:", arrayNumeros)

	// Isso não é permitido, pois arrays têm tamanho fixo
	//arrayNumeros = append(arrayNumeros, 6)

	arrayNumeros[4] = 10
	fmt.Println("Array de números após alteração:", arrayNumeros)

	fmt.Printf("Tipo do array: %T\n", arrayNumeros)

	// Slices podem crescer dinamicamente
	sliceNumeros := []int{1, 2, 3, 4, 5}
	fmt.Println("Slice de números:", sliceNumeros)
	
	sliceNumeros = append(sliceNumeros, 6)
	fmt.Println("Slice de números após adicionar elemento:", sliceNumeros)
	fmt.Printf("Tipo do slice: %T\n", sliceNumeros)
}