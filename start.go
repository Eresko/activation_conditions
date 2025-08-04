package main

import (
	"fmt"
	"log"
	"activation-service.com/CheckService"
	"activation-service.com/Service"
	"github.com/joho/godotenv"
)

type User struct {
	Username string `json:"email"`
	Password string `json:"password"`
}

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}
func main() {

	token := Service.Login()
	fmt.Println(token)
	streamers := Service.GetElementActivation(token)
	for i := range streamers {
		CheckService.CheckConditionActivation(token, streamers[i])
	}

	//for i := range streamers {
	//   fmt.Println(streamers[i])
	//   tokenTwitchResult := Service.RefreshToken(streamers[i].Refresh_token)
	//   fmt.Println(tokenTwitchResult)
	//   Service.UpdateToken(tokenTwitchResult,token,streamers[i].Id)
	// }
}
