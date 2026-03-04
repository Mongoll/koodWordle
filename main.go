package main

import (
	"fmt"
	"koodWordle/game"
	"koodWordle/io"
	"os"
	"strconv"
)

func main() {
	words, err := io.LoadWords("wordle-words.txt")
	if err != nil || len(words) == 0 {
		fmt.Println("Word list file not found.")
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	var username string
	fmt.Print("Enter your username: ")
	fmt.Scanln(&username)

	if len(os.Args) != 2 {
		fmt.Println("Invalid word number.")
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	index, err := strconv.Atoi(os.Args[1])
	if err != nil || index < 0 || index >= len(words) {
		fmt.Println("Invalid word number.")
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	secretWord := words[index]

	fmt.Println("Welcome to Wordle! Guess the 5-letter word.")
	fmt.Print("Enter your guess: ")

	game.StartGame(secretWord, username, words)
}