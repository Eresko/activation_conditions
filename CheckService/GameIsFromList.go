package CheckService

import (
	"log"
	"github.com/joho/godotenv"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}
func ContainsString(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func GameIsFromList(topic string, login string) bool {

	var gamelist = []string{
		"Hogwarts Legacy",
		"Call of Duty: Modern Warfare II",
		"Call of Duty: Warzone",
		"Star Wars Jedi: Survivor",
		"Dead Island 2",
		"Resident Evil 4",
		"The Last of Us",
		"FORSPOKEN",
	}

	var streamers = []string{
		"thomasPASTE",
		"Emzia",
		"upliftudev",
	}
	if ContainsString(streamers, login) == false {
		return true
	}
	if ContainsString(gamelist, topic) == false {
		return true
	}

	return false

}
