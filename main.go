package main

import (
	"fmt"
	"koodWordle/game"
	"koodWordle/io"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Please provide a number as command line argument")
		return
	}

	index, err := strconv.Atoi(os.Args[1])
	if err != nil || index < 0 {
		fmt.Println("Invalid command-line argument. Please launch with a valid number.")
		return
	}

	words, err := io.LoadWords("wordle-words.txt")
	if err != nil {
		fmt.Println("Word list file not found.")
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	if index >= len(words) {
		fmt.Println("Invalid command-line argument. Please launch with a valid number.")
		return
	}

	// Всё прошло — спрашиваем имя пользователя
	var username string
	fmt.Print("Enter your username: ")
	fmt.Scanln(&username)

	secretWord := words[index]

	fmt.Println("Welcome to Wordle! Guess the 5-letter word.")
	fmt.Print("Enter your guess: ")

	game.StartGame(secretWord, username)
}