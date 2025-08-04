package Service

import (
	"context"
	"fmt"
	"encoding/json"
	"activation-service.com/Types"
	"os"
	"log"
	"github.com/go-redis/redis/v8"
	"github.com/joho/godotenv"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func Send(message Types.ConditionResult) {
	ctx := context.Background()
	channel, exists := os.LookupEnv("NOTIFICATION_CHANEL")
	if !exists {
		log.Fatal(channel)
	}

	port, exists := os.LookupEnv("PORT_REDIS")
	if !exists {
		log.Fatal(port)
	}
	// Создаем клиента Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:" + port,
		DB:   0, // используемая база данных
	})

	// Проверка соединения
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Println("Ошибка подключения к Redis:", err)
		return
	}
	fmt.Println("Ответ от Redis:", pong)

	// Отправляем сообщение в канал

	data, err := json.Marshal(message)
	if err != nil {
		log.Fatal(err)
	}
	err = rdb.Publish(ctx, channel, data).Err()
	if err != nil {
		fmt.Println("Ошибка при публикации сообщения:", err)
		return
	}

	fmt.Printf("Сообщение '%s' отправлено в канал '%s'\n", message, channel)
}
