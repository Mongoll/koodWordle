package main

import (
	"bufio"
	"fmt"
	"koodwordle/game"
	"koodwordle/io"
	"koodwordle/model"
	"os"
	"strconv"
	"strings"
)

const ( // Create constants for ANSI color codes and max attempts
	Green  = "\u001B[32m"
	Yellow = "\u001B[33m"
	White  = "\u001B[37m"
	Reset  = "\u001B[0m"
	MaxAttempts = 6
)

func main() {
	// Check if the word index is provided as a comand-line argument
	if len(os.Args) < 2 {
		fmt.Println("Missing word index.")
		return
	}
	// Convert the word index from string to integer
	index, err := strconv.Atoi(os.Args[1])
	if err != nil || index < 0 {
		fmt.Println("Invalid word index.")
		return
	}
	// Load the word list and select the secret word based on the provider index
	words, err := game.LoadWords("wordle-words.txt")
	if err != nil || index >= len(words) {
		fmt.Println("Error loading word list.")
		return
	}
	// Convert the secret word to lowercase for case-insensitive comparison
	secret := strings.ToLower(words[index])
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Enter your username:")
	if !scanner.Scan() {
		return
	}
	username := scanner.Text()

	fmt.Println("Welcome to Wordle! Guess the 5-letter word.")
	// Initialize variables to track attempts, game status, and remaining letters
	attempts := 0
	won := false
	remainingLetters := io.InitAlphabet()
	// Main game loop that continues until the player runs out of attempts or guesses the word
	for attempts < MaxAttempts {
		fmt.Println("Enter your guess:")
		if !scanner.Scan() {
			return
		}
		// Convert the player's guess to lowercase and validate its length
		guess := strings.ToLower(scanner.Text())
		if len(guess) != 5 {
			continue
		}
		// Increment the attempt count and generate feedback based on the player's guess
		attempts++

		feedback, updatedLetters := model.GenerateFeedback(secret, guess, remainingLetters)
		remainingLetters = updatedLetters

		fmt.Println("Feedback:", feedback)
		fmt.Println("Remaining letters:", strings.Join(remainingLetters, " "))
		fmt.Println("Attempts remaining:", MaxAttempts-attempts)
		// Check if the player's guess matches the secret word
		if guess == secret {
			won = true
			break
		}
	}

	if !won {
		fmt.Println("You lost! The word was:", strings.ToUpper(secret))
	} else {
		fmt.Println("Congratulations! You guessed the word!")
	}
	// Save the player's status and ask if they want to see their stats
	model.SaveStats(username, secret, attempts, won)

	fmt.Println("Do you want to see your stats? (yes/no):")
	if scanner.Scan() && strings.ToLower(scanner.Text()) == "yes" {
		model.ShowStats(username)
	}

	fmt.Println("Press Enter to exit...")
	scanner.Scan()
}