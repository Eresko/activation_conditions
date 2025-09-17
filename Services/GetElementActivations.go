package Service

import (
	"activation-service.com/Types"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"github.com/joho/godotenv"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func GetElementActivation(token string) []Types.StreamerType {
	url, exists := os.LookupEnv("URL")
	if !exists {
		log.Fatal(url)
	}
	var bearer = "Bearer " + token
	req, err := http.NewRequest("GET", url+"activation-service/get-element", nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Authorization", bearer)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var streamerResponse []Types.StreamerType
	bodyBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	bodyString := string(bodyBytes)
	fmt.Println(bodyString)
	dataStreamers := []byte(bodyString)
	errToken := json.Unmarshal(dataStreamers, &streamerResponse)
	if errToken != nil {
		log.Fatal("ответ пустой2: %s", err)
		log.Fatal(err)
	}
	fmt.Println("ON")
	fmt.Println(streamerResponse)
	fmt.Println("ON")
	return streamerResponse
}
