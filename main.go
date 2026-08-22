package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("# JOGO DA ADIVINHAÇÃO")

	fmt.Println(
		"Um número será sorteado entre 1 e 100. Tente adivinhar qual é o número sorteado!",
	)

	x := rand.Int64N(101) // Gera um número aleatório entre 0 e 100 (obs: 101 é exclusivo, então o número máximo gerado será 100)
	scanner := bufio.NewScanner(os.Stdin)
	guesses := [10]int64{}

	for i := 0; i < len(guesses); i++ {
		fmt.Printf("Digite o %dº palpite: ", i+1)

		scanner.Scan()

		guess := scanner.Text()
		guess = strings.TrimSpace(guess)

		guessInt, err := strconv.ParseInt(guess, 10, 64) // ParseInt(string, base, bitSize)

		if err != nil {
			fmt.Println("O seu palpite tem que ser um número inteiro. Tente novamente.")
			return
		}

		switch {
		case guessInt < x:
			fmt.Println("Você errou. O número sorteado é maior que ", guessInt)
		case guessInt > x:
			fmt.Println("Você errou. O número sorteado é menor que ", guessInt)
		case guessInt == x:
			guesses[i] = guessInt

			fmt.Println("Parabéns! Você acertou o número sorteado!")
			fmt.Println("------------------------------------------------------------")
			fmt.Printf("* Número sorteado: %d\n", x)
			fmt.Printf("* Total de palpites: %d\n", i+1)
			fmt.Printf("* Palpites: %v\n", guesses[:i+1]) // O slice [:i] retorna os palpites anteriores ao palpite atual (onde i não é incluído)
			return
		}

		guesses[i] = guessInt
	}

	fmt.Println("Que pena, vocé perdeu!")
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("* Número sorteado: %d\n", x)
	fmt.Printf("* Total de palpites: %d\n", len(guesses))
	fmt.Printf("* Palpites: %v\n", guesses)
}
