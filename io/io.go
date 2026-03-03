package io

import (
	"strings"
)


func InitAlphabet() []string {
	letters := []string{}
	for ch := 'A'; ch <= 'Z'; ch++ {
		letters = append(letters, string(ch))
	}
	return letters
}

func RemoveLetter(letters *[]string, ch rune) {
	upper := strings.ToUpper(string(ch))
	for i, l := range *letters {
		if l == upper {
			*letters = append((*letters)[:i], (*letters)[i+1:]...)
			return
		}
	}
}