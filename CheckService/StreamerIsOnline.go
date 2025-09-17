package CheckService

import (
	"strconv"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"github.com/joho/godotenv"
)

type OnlineResponse struct {
	Result bool
}

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func StreamerIsOnline(token string, streamerId int) bool {
	url, exists := os.LookupEnv("URL")
	if !exists {
		log.Fatal(url)
	}
	var bearer = "Bearer " + token
	url = url + "activation-service/active-streamer/" + strconv.Itoa(streamerId)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal("ответ пустой: %s", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Authorization", bearer)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	bodyBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("ответ пустой2: %s", err)
		log.Fatal(err)
	}
	var response OnlineResponse
	bodyString := string(bodyBytes)
	dataTokens := []byte(bodyString)
	errToken := json.Unmarshal(dataTokens, &response)

	fmt.Println(bodyString)

	if errToken != nil {
		log.Fatal("ответ пустой2: %s", errToken)
		log.Fatal(errToken)
	}
	return response.Result
}
