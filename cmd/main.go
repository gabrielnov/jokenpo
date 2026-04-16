package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"github.com/gabrielnov/jokenpo/internal/engine"
)

func main() {
	game := engine.NewJokenpoEngine()
	scanner := bufio.NewScanner(os.Stdin)

	var userMove engine.Move

	for {
		fmt.Print("Faça a sua jogada (pedra, papel ou tesoura): ")
		if !scanner.Scan() {
			return
		}

		input := strings.ToLower(strings.TrimSpace(scanner.Text()))

		move, err := game.GetMove(input)

		if err != nil {
			fmt.Println(err)
			continue
		}

		userMove = move
		break
	}

	compMove := engine.Move(rand.Intn(3))

	fmt.Println("--------------------")
	fmt.Printf("Você jogou:         %s\n", userMove)
	fmt.Printf("O computador jogou: %s\n", compMove)
	fmt.Println("--------------------")

	resultado := game.DetermineResult(userMove, compMove)
	fmt.Printf("\nResultado: %s\n", resultado)
}
