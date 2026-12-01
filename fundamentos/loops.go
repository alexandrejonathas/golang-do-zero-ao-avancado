package fundamentos

import "fmt"

func RunLoops() {

	for i := 0; i < 5; i++ {
		fmt.Println("for_index:", i)
	}

	for k := 0; k < 5; k++ {
		if k == 2 {
			continue // Pula a iteração atual e continua para a próxima
		}
		fmt.Println("for_continue_break_index:", k)
	}

	for m := 0; m < 5; m++ {
		if m == 3 {
			break // Sai do loop quando m for igual a 3
		}
		fmt.Println("for_break_index:", m)
	}

	texto := "palavra"

	for n :=0; n < len(texto); n++ {
		fmt.Println("for_string_index:", n, "letra:", string(texto[n]))
	}

	for o := 0; o < 2; o++ {
		for p := 0; p < 2; p++ {
			fmt.Println("for_nested_index:", o, p)
		}
	}

	for num := 1; num < 10; num++ {
		for mult := 1; mult <= 10; mult++ {
			fmt.Printf("%d x %d = %d\n", num, mult, num*mult)
		}
		fmt.Println()
	}	

	// Loop while
	var j int = 0
	for j < 5 {
		fmt.Println("while_index:", j)
		j++
	}

}