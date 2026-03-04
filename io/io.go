package io

import (
	"bufio"
	"encoding/csv"
	"os"
	"strconv"
	"strings"
)

func LoadWords(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	// read words line by line
	words := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		words = append(words, strings.ToLower(scanner.Text()))
	}
	return words, scanner.Err()
}
// SaveStats appends a new game result to stats.csv
func SaveStats(username, secret string, attempts int, win bool) {
	file, _ := os.OpenFile("stats.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()

	result := "loss"
	if win {
		result = "win"
	}
	writer.Write([]string{username, secret, strconv.Itoa(attempts), result})
}
// LoadUserStats reads stats.csv and calculates games played, games won, and average attempts for a given username
func LoadUserStats(username string) (gamesPlayed int, gamesWon int, avg float64) {
	file, err := os.Open("stats.csv")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := csv.NewReader(file)
	records, _ := scanner.ReadAll()

	totalAttempts := 0
	for _, r := range records {
		if r[0] == username {
			gamesPlayed++
			attempts, _ := strconv.Atoi(r[2])
			totalAttempts += attempts
			if r[3] == "win" {
				gamesWon++
			}
		}
	}
	if gamesPlayed > 0 {
		avg = float64(totalAttempts) / float64(gamesPlayed)
	}
	return
}