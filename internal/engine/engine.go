package engine

import (
	"errors"
)

// Move and constants with the valid options
type Move int

const (
	Rock Move = iota
	Paper
	Scissors
	Invalid
)

var ErrInvalidMove = errors.New("as jogadas válidas são: pedra, papel ou tesoura")

// GameEngine defines the behavior of any rock paper scissors game
type GameEngine interface {
	DetermineResult(user, computer Move) string
	GetMove(input string) (Move, error)
	ValidMoves() []Move
}

// jokenpoEngine is a concrete implementation of the engine
type jokenpoEngine struct {
	beats        map[Move]Move
	stringToMove map[string]Move
}

// NewJokenpoEngine is a constructor that returns the interface
func NewJokenpoEngine() GameEngine {
	return &jokenpoEngine{
		beats: map[Move]Move{
			Rock:     Scissors,
			Paper:    Rock,
			Scissors: Paper,
		},
		stringToMove: map[string]Move{
			"pedra":   Rock,
			"papel":   Paper,
			"tesoura": Scissors,
		},
	}
}

func (e *jokenpoEngine) GetMove(input string) (Move, error) {
	move, exists := e.stringToMove[input]
	if !exists {
		return Invalid, ErrInvalidMove
	}
	return move, nil
}

func (e *jokenpoEngine) DetermineResult(user, computer Move) string {
	if user == computer {
		return "O jogo empatou!"
	}
	if e.beats[user] == computer {
		return "Você venceu!"
	}
	return "O computador venceu."
}

func (e *jokenpoEngine) ValidMoves() []Move {
	return []Move{Rock, Paper, Scissors}
}

func (m Move) String() string {
	names := map[Move]string{
		Rock:     "Pedra",
		Paper:    "Papel",
		Scissors: "Tesoura",
	}
	if name, ok := names[m]; ok {
		return name
	}
	return "Unknown"
}
