package CheckService

import (
	"activation-service.com/Types"
	"log"
	"github.com/joho/godotenv"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func StreamerOverlayActive(status Types.StreamerStatusType) bool {

	return status.NumberOfClients > 0

}
