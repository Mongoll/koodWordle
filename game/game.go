package game

import (
	"bufio"
	"fmt"
	"koodWordle/io"
	"os"
	"strings"
)

const (
	Green       = "\u001B[32m"
	Yellow      = "\u001B[33m"
	White       = "\u001B[37m"
	Reset       = "\u001B[0m"
	MaxAttempts = 6
)

func StartGame(secretWord, username string, wordList []string) {
	scanner := bufio.NewScanner(os.Stdin)
	attempts := 0
	// Initialize remaining letters map
	remainingLetters := make(map[rune]bool)
	for ch := 'A'; ch <= 'Z'; ch++ {
		remainingLetters[ch] = true
	}

	win := false
	// Game loop
	for attempts < MaxAttempts {
		if !scanner.Scan() { //if user input is not available, exit the game
			return
		}
		guess := strings.ToLower(strings.TrimSpace(scanner.Text()))
		
		// Validate guess
		if len(guess) != len(secretWord) {
			fmt.Printf("Your guess must be exactly %d letters long.\n", len(secretWord))
			fmt.Print("Enter your guess:  ")
			continue
		}

		// Check if guess contains only lowercase letters
		valid := true
		for _, r := range guess {
			if r < 'a' || r > 'z' {
				valid = false
				break
			}
		}

		// If guess is not valid, prompt user again
		if !valid {
			fmt.Println("Your guess must only contain lowercase letters.")
			fmt.Print("Enter your guess:  ")
			continue
		}

		// Check if guess is in the word list
		if !isInWordList(guess, wordList) {
			fmt.Println("Word not in list. Please enter a valid word.")
			fmt.Print("Enter your guess:  ")
			continue
		}

		// Increment attempts after validating the guess
		attempts++

		// Check for win condition
		if guess == secretWord {
			fmt.Println("Congratulations! You've guessed the word correctly.")
			win = true
			break
		}

		// Generate feedback and update remaining letters
		feedback := GenerateFeedback(secretWord, guess)
		UpdateRemainingLetters(remainingLetters, guess, secretWord)

		fmt.Println("Feedback:", feedback)
		printRemainingLetters(remainingLetters)
		fmt.Printf("Attempts remaining:  %d\n", MaxAttempts-attempts)

		// Prompt for next guess if attempts are still available
		if attempts < MaxAttempts {
    		fmt.Print("Enter your guess:  ")
		}
	}

	// If user has used all attempts without winning, reveal the secret word
	if !win {
		fmt.Printf("Game over. The correct word was: %s\n", secretWord)
	}

	io.SaveStats(username, secretWord, attempts, win)

	fmt.Print("Do you want to see your stats? (yes/no): ")
	if scanner.Scan() {
		answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if answer == "yes" {
			ShowStats(username)
		}
		fmt.Println("Press Enter to exit...")
			scanner.Scan()
	}	
}

// Helper function to check if a word is in the word list
func isInWordList(word string, wordList []string) bool {
	for _, w := range wordList {
		if word == w {
			return true
		}
	}
	return false
}

// GenerateFeedback creates feedback string with colored letters based on the guess and secret word
func GenerateFeedback(secret, guess string) string {
	feedback := make([]string, len(secret))
	used := make([]bool, len(secret))


	for i := 0; i < len(secret); i++ {
		if guess[i] == secret[i] {
			feedback[i] = Green + strings.ToUpper(string(guess[i])) + Reset
			used[i] = true
		}
	}

	for i := 0; i < len(secret); i++ {
		if feedback[i] != "" {
			continue
		}
		found := false
		for j := 0; j < len(secret); j++ {
			if !used[j] && guess[i] == secret[j] {
				found = true
				used[j] = true
				break
			}
		}
		if found {
			feedback[i] = Yellow + strings.ToUpper(string(guess[i])) + Reset
		} else {
			feedback[i] = White + strings.ToUpper(string(guess[i])) + Reset
		}
	}

	return strings.Join(feedback, "")
}

// remove letters from remaining letters map if they are not in the secret word
func UpdateRemainingLetters(remaining map[rune]bool, guess, secret string) {
	for _, r := range guess {
		letter := rune(strings.ToUpper(string(r))[0])
		if !strings.ContainsRune(secret, r) {
			delete(remaining, letter)
		}
	}
}

// print remaining letters in alphabetical order
func printRemainingLetters(remaining map[rune]bool) {
	letters := []string{}
	for ch := 'A'; ch <= 'Z'; ch++ {
		if remaining[ch] {
			letters = append(letters, string(ch))
		}
	}
	fmt.Println("Remaining letters:", strings.Join(letters, " ")+" ")
}

func ShowStats(username string) {
	gamesPlayed, gamesWon, avg := io.LoadUserStats(username)
	fmt.Printf("Stats for %s:\n", username)
	fmt.Printf("Games played: %d\n", gamesPlayed)
	fmt.Printf("Games won: %d\n", gamesWon)
	fmt.Printf("Average attempts per game: %.2f\n", avg)
}