package Service

import (
	"encoding/json"
	"activation-service.com/Types"
	"encoding/base64"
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
func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}

func GetStatusStreamer(streamerExternalId string) Types.StreamerStatusType {
	url, exists := os.LookupEnv("URL_STREAMER_CONTROL")
	if !exists {
		log.Fatal(url)
	}
	var endpoint = url + "/api/overlay/status/" + streamerExternalId
	fmt.Println(endpoint)
	//var bearer = "Bearer " + token
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Add("Authorization", "Basic "+basicAuth("root", "2T6caJt7gP"))
	req.Header.Set("Content-Type", "application/json")
	//req.Header.Add("Authorization", bearer)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var streamerResponse Types.StreamerStatusType
	bodyBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	bodyString := string(bodyBytes)
	dataToken := []byte(bodyString)
	errToken := json.Unmarshal(dataToken, &streamerResponse)
	if errToken != nil {
		log.Fatal(err)
	}
	fmt.Println(bodyString)
	fmt.Println(streamerResponse)
	return streamerResponse
}
