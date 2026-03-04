package game

import (
	"bufio"
	"fmt"
	"koodWordle/io"
	"os"
	"strings"
)

const (
	Green  = "\u001B[32m"
	Yellow = "\u001B[33m"
	White  = "\u001B[37m"
	Reset  = "\u001B[0m"
	MaxAttempts = 6
)

func StartGame(secretWord, username string) {
	attempts := 0
	remainingLetters := map[rune]bool{}
	for ch := 'A'; ch <= 'Z'; ch++ {
		remainingLetters[ch] = true
	}

	scanner := bufio.NewScanner(os.Stdin)
	win := false

	for attempts < MaxAttempts {
		fmt.Print("Enter your guess: ")
		if !scanner.Scan() {
			break // Ctrl+D
		}
		guess := strings.ToLower(scanner.Text())
		if len(guess) != len(secretWord) {
			fmt.Printf("Your guess must be %d letters.\n", len(secretWord))
			fmt.Print("Enter your guess: ")
			continue
		}

		// check if guess contains only lowercase letters
		valid := true
		for _, r := range guess {
			if r < 'a' || r > 'z' {
				valid = false
				break
			}
		}
		if !valid {
			fmt.Println("Your guess must only contain lowercase letters.")
			fmt.Print("Enter your guess: ")
			continue
		}

		attempts++
		feedback := GenerateFeedback(secretWord, guess)
		UpdateRemainingLetters(remainingLetters, guess, secretWord)

		fmt.Println("Feedback:", feedback)
		printRemainingLetters(remainingLetters)
		fmt.Printf("Attempts remaining: %d\n", MaxAttempts-attempts)

		if guess == secretWord {
			fmt.Println("Congratulations! You guessed the word.")
			win = true
			break
		}
	}

	if !win {
		fmt.Printf("Game over! The word was: %s\n", strings.ToUpper(secretWord))
	}

	// save stats
	io.SaveStats(username, secretWord, attempts, win)

	// Question to show stats
	fmt.Print("Do you want to see your stats? (yes/no): ")
	if !scanner.Scan() {
		return
	}
	answer := strings.ToLower(scanner.Text())
	if answer == "yes" {
		ShowStats(username)
	}
	fmt.Println("Press Enter to exit...")
	scanner.Scan()
}

func GenerateFeedback(secret, guess string) string {
	feedback := make([]string, 5)
	used := make([]bool, 5)

	// first pass for green lettwrs
	for i := 0; i < 5; i++ {
		if guess[i] == secret[i] {
			feedback[i] = Green + strings.ToUpper(string(guess[i])) + Reset
			used[i] = true
		}
	}

	// and second pass for yellow and white letters
	for i := 0; i < 5; i++ {
		if feedback[i] != "" {
			continue
		}
		found := false
		for j := 0; j < 5; j++ {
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

func UpdateRemainingLetters(remaining map[rune]bool, guess, secret string) {
	for _, r := range guess {
		letter := rune(strings.ToUpper(string(r))[0])

		// if letter is not in the secret word, remove it from remaining letters
		if !strings.ContainsRune(secret, r) {
			delete(remaining, letter)
		}
	}
}

func printRemainingLetters(remaining map[rune]bool) {
	letters := []string{}
	for ch := 'A'; ch <= 'Z'; ch++ {
		if remaining[ch] {
			letters = append(letters, string(ch))
		}
	}
	fmt.Println("Remaining letters:", strings.Join(letters, " "))
}

func ShowStats(username string) {
	gamesPlayed, gamesWon, avg := io.LoadUserStats(username)
	fmt.Printf("Stats for %s:\n", username)
	fmt.Printf("Games played: %d\n", gamesPlayed)
	fmt.Printf("Games won: %d\n", gamesWon)
	fmt.Printf("Average attempts per game: %.2f\n", avg)
}