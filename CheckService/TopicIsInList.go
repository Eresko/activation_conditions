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

func TopicsInList(topic string, topics []string) bool {
	if len(topics) == 0 {
		return true
	}
	return ContainsString(topics, topic)

}
