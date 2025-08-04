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

func CampaignSpecificGames(topic string) bool {

	var gamelist = []string{
		"Counter-Strike",
		"Escape from Tarkov",
		"Fortnite",
		"Call of Duty: Warzone",
		"Call of Duty: Modern Warfare III",
		"Apex Legends",
	}
	return ContainsString(gamelist, topic)

}
