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

func StreamerOverlayAspectRation(status Types.StreamerStatusType) bool {
	if len(status.ClientsDetails) == 0 {
		return false
	}
	return status.ClientsDetails[0].AspectRatio == "16:9"

}
