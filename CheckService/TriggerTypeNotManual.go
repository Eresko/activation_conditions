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

func TriggerTypeNotManual(triggerType string) bool {

	if triggerType != "manual_trigger" && triggerType != "manual" {
		return true
	}
	return false
}
