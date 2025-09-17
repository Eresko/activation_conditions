package CheckService

import (
	//"bytes"
	"fmt"
	"reflect"
	"activation-service.com/Types"
	"activation-service.com/Service"
	"log"
	"github.com/joho/godotenv"
	"encoding/json"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func CheckConditionActivation(token string, streamer Types.StreamerType) {

	streamerOnline := StreamerIsOnline(token, streamer.StreamerAccountId)
	condition := Types.Condition{
		Online:                    false,
		TriggerType:               false,
		GameIsFromList:            false,
		TopicIsInList:             false,
		AccessTokenIsValid:        false,
		StreamerOverlayActive:     false,
		AspectRatioIs169:          false,
		ParticipationStatusActive: false,
		DisplaysLimitNotReached:   false,
		DelayFromStartExpired:     false,
		FrequencyTimeoutExpired:   false,
		StartChainOverlay:         false,
	}
	if streamerOnline == false {
		conditionFalseResult := Types.ConditionResult{
			ParticipationId: streamer.Id,
			Type:            "GO",
			StreamerName:    streamer.Login,
			Passed:          false,
			Condition:       condition,
		}
		messageQueue, err := json.Marshal(conditionFalseResult)
		Service.SendQueue(messageQueue)
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	var status = Service.GetStatusStreamer(streamer.StreamerExternalId)

	condition = Types.Condition{
		Online:                    streamerOnline,
		TriggerType:               TriggerTypeNotManual(streamer.TriggerType),
		GameIsFromList:            GameIsFromList(streamer.Topic, streamer.Login),
		TopicIsInList:             TopicsInList(streamer.Topic, streamer.Topics),
		AccessTokenIsValid:        streamer.AccessTokenIsValid,
		StreamerOverlayActive:     StreamerOverlayActive(status),
		AspectRatioIs169:          StreamerOverlayAspectRation(status),
		ParticipationStatusActive: ParticipationStatusActive(streamer.Status),
		DisplaysLimitNotReached:   streamer.DisplaysLimitNotReached,
		DelayFromStartExpired:     streamer.DelayFromStartExpired,
		FrequencyTimeoutExpired:   streamer.FrequencyTimeoutExpired,
		StartChainOverlay:         streamer.StartChainOverlay,
	}
	val := reflect.ValueOf(condition)
	typ := reflect.TypeOf(condition)
	passed := true
	for i := 0; i < val.NumField(); i++ {
		fieldVal := val.Field(i)
		fieldType := typ.Field(i)
		if fieldVal.Interface() == false {
			passed = false
		}
		fmt.Printf("Поле: %s, Значение: %v\n", fieldType.Name, fieldVal.Interface())
	}

	passedFrequency := true
	for i := 0; i < val.NumField(); i++ {
		fieldVal := val.Field(i)
		fieldType := typ.Field(i)
		if fieldVal.Interface() == false && fieldType.Name != "FrequencyTimeoutExpired" {
			passedFrequency = false
		}
		fmt.Printf("Поле: %s, Значение: %v\n", fieldType.Name, fieldVal.Interface())
	}

	conditionResult := Types.ConditionResult{
		ParticipationId: streamer.Id,
		Type:            "GO",
		StreamerName:    streamer.Login,
		Passed:          passed,
		PassedFrequency: passedFrequency,
		Condition:       condition,
	}
	messageQueue, err := json.Marshal(conditionResult)
	if err != nil {
		log.Fatal(err)
	}
	Service.SendQueue(messageQueue)
	Service.Send(conditionResult)
	if passed == true {
		Service.CreateActivation(token, streamer.Id)
	}

}
