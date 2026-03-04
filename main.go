package main

import (
	"fmt"
	"koodWordle/game"
	"koodWordle/io"
	"os"
	"strconv"
)

func main() {
	// Check comand-line arguments
	if len(os.Args) != 2 {
		fmt.Println("Please provide a number as command line argument")
		return
	}

	index, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Invalid command-line argument. Please launch with a valid number.")
		return
	}

	// Word list loading
	words, err := io.LoadWords("wordle-words.txt")
	if err != nil {
		fmt.Println("Word list file not found.")
		return
	}

	if index < 0 || index >= len(words) {
		fmt.Println("Invalid word number.")
		return
	}

	secretWord := words[index]

	// User input for username
	var username string
	fmt.Print("Enter your username: ")
	fmt.Scanln(&username)
	fmt.Printf("Welcome to Wordle!Guess the 5-letter word.")

	// Run the game
	game.StartGame(secretWord, username)
}