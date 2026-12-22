package games

import (
	"log"
	"strings"
)

func checkError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func contains(list []string, match string) bool {
	for _, elem := range list {
		if strings.EqualFold(elem, match) {
			return true
		}
	}
	return false
}
