package CheckService

import (
	//"bytes"
	"fmt"
	"reflect"
	"activation-service.com/Types"
	"activation-service.com/Service"
	"log"
	"github.com/joho/godotenv"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func CheckConditionActivation(token string, streamer Types.StreamerType) {

	var status = Service.GetStatusStreamer(streamer.StreamerExternalId)

	condition := Types.Condition{
		Online:                    StreamerIsOnline(token, streamer.StreamerAccountId),
		TriggerType:               TriggerTypeNotManual(streamer.TriggerType),
		GameIsFromList:            GameIsFromList(streamer.Topic, streamer.Login),
		CampaignSpecificGames:     CampaignSpecificGames(streamer.Topic),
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
	conditionResult := Types.ConditionResult{
		ParticipationId: streamer.Id,
		Type:            "GO",
		StreamerName:    streamer.Login,
		Passed:          passed,
		Condition:       condition,
	}
	Service.Send(conditionResult)
	if passed == true {
		Service.CreateActivation(token, streamer.Id)
	}

}
