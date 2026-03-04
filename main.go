package main

import (
	"fmt"
	"koodwordle/game"
	"koodwordle/io"
	"os"
	"strconv"
)

func main() {
	// Check comand-line arguments
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <word-index>")
		return
	}

	index, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Invalid argument. Must be a number.")
		return
	}

	// Word list loading
	words, err := io.LoadWords("wordle-words.txt")
	if err != nil {
		fmt.Println("Word list file not found.")
		return
	}

	if index < 0 || index >= len(words) {
		fmt.Println("Word index out of range.")
		return
	}

	secretWord := words[index]

	// User input for username
	var username string
	fmt.Print("Enter your username: ")
	fmt.Scanln(&username)

	fmt.Printf("Welcome to Wordle!\nGuess the 5-letter word.\n")

	// Run the game
	game.StartGame(secretWord, username)
}