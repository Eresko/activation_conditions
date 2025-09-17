package Service

import (
	"log"
	"os"
	"github.com/joho/godotenv"
	"github.com/streadway/amqp"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}
func SendQueue(message []byte) {
	// Подключаемся к RabbitMQ
	queue, exists := os.LookupEnv("QUEUE")
	rabbit_url, exists := os.LookupEnv("RABBIT_URL")
	if !exists {
		log.Fatalf("Не считал значения", exists)

		return
	}
	conn, err := amqp.Dial(rabbit_url)
	if err != nil {
		log.Fatalf("Не удалось подключиться к RabbitMQ: %s", err)
	}
	defer conn.Close()

	// Открываем канал
	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Не удалось открыть канал: %s", err)
	}
	defer ch.Close()

	// Объявляем очередь (если ее нет)
	q, err := ch.QueueDeclare(
		queue, // имя очереди
		false, // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		log.Fatalf("Не удалось объявить очередь: %s", err)
	}

	// Отправляем сообщение в очередь

	err = ch.Publish(
		"",     // exchange
		q.Name, // routing key (имя очереди)
		false,  // mandatory
		false,  // immediate
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(message),
		})
	if err != nil {
		log.Fatalf("Не удалось отправить сообщение: %s", err)
	}

	log.Printf("Сообщение отправлено: %s", message)
}
