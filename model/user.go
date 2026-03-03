package model

import (
	"encoding/csv"
	"fmt"
	"koodwordle/io"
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

func GenerateFeedback(secret, guess string, remaining []string) (string, []string) {
	secretRunes := []rune(secret)
	guessRunes := []rune(guess)

	feedback := ""
	used := make([]bool, 5)

	// First pass - greens
	for i := 0; i < 5; i++ {
		if guessRunes[i] == secretRunes[i] {
			feedback += Green + strings.ToUpper(string(guessRunes[i])) + Reset
			used[i] = true
			io.RemoveLetter(&remaining, guessRunes[i])
		} else {
			feedback += "_"
		}
	}

	// Second pass - yellows & whites
	final := ""
	for i := 0; i < 5; i++ {
		if guessRunes[i] == secretRunes[i] {
			final += Green + strings.ToUpper(string(guessRunes[i])) + Reset
			continue
		}

		found := false
		for j := 0; j < 5; j++ {
			if !used[j] && guessRunes[i] == secretRunes[j] {
				found = true
				used[j] = true
				break
			}
		}

		if found {
			final += Yellow + strings.ToUpper(string(guessRunes[i])) + Reset
		} else {
			final += White + strings.ToUpper(string(guessRunes[i])) + Reset
			io.RemoveLetter(&remaining, guessRunes[i])
		}
	}

	return final, remaining
}

func SaveStats(username, secret string, attempts int, won bool) {
	file, _ := os.OpenFile("stats.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()

	writer := csv.NewWriter(file)
	result := "loss"
	if won {
		result = "win"
	}
	writer.Write([]string{username, secret, strconv.Itoa(attempts), result})
	writer.Flush()
}

func ShowStats(username string) {
	file, err := os.Open("stats.csv")
	if err != nil {
		fmt.Println("No stats available.")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, _ := reader.ReadAll()

	total := 0
	wins := 0
	totalAttempts := 0

	for _, row := range records {
		if row[0] == username {
			total++
			attempts, _ := strconv.Atoi(row[2])
			totalAttempts += attempts
			if row[3] == "win" {
				wins++
			}
		}
	}

	if total == 0 {
		fmt.Println("No games played yet.")
		return
	}

	avg := float64(totalAttempts) / float64(total)

	fmt.Println("Stats for", username+":")
	fmt.Println("Games played:", total)
	fmt.Println("Games won:", wins)
	fmt.Printf("Average attempts per game: %.2f\n", avg)
}