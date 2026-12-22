package games

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/bwmarrin/discordgo"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var Token string

func Run() {
	discord, err := discordgo.New("Bot " + Token)
	checkError(err)

	discord.AddHandler(newMessage)

	discord.Open()
	defer discord.Close()

	fmt.Println("Online")
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

var game Game
var validRoles = []string{"medic", "detective", "tanner", "mafioso", "mason", "lovers"}

func countMafia(s []string) int {
	var count int
	for _, role := range s {
		if role == "mafioso" {
			count++
		}
	}
	return count
}

func printRoles(s []string) string {
	output := "CURRENT ROLES:\n"
	for _, role := range s {
		caser := cases.Title(language.AmericanEnglish)
		titled := caser.String(role)
		output += fmt.Sprintf("%s\n", titled)
	}
	return output
}
