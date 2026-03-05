package main

import (
	"fmt"
	"koodWordle/game"
	"koodWordle/io"
	"koodWordle/messages"
	"os"
	"strconv"
)

func main() {
	words, err := io.LoadWords("wordle-words.txt")
	if err != nil || len(words) == 0 {
		fmt.Println(messages.WordListNotFound)
		fmt.Println(messages.PressEnterExit)
		fmt.Scanln()
		return
	}

	if len(os.Args) != 2 {
		fmt.Println(messages.MissingArgument)
		return
	}

	index, err := strconv.Atoi(os.Args[1])
	
	if err != nil {
		fmt.Println(messages.InvalidArgument)
		return
	}
	var username string
	fmt.Print(messages.EnterUsername)
	n, err := fmt.Scanln(&username)
	if n == 0 || err != nil {
    	return
	}

	if index < 0 || index >= len(words) {
		fmt.Println(messages.InvalidWordNum)
		fmt.Println(messages.PressEnterExit)
		fmt.Scanln()
		return
	}

	secretWord := words[index]

	fmt.Println(messages.WelcomeMessage)
	fmt.Print(messages.EnterGuess)

	game.StartGame(secretWord, username, words)
}