module activation-service.com

go 1.13

replace activation-service.com/Service => ./Services

replace activation-service.com/CheckService => ./CheckService

replace activation-service.com/Types => ./Types

require (
	activation-service.com/CheckService v0.0.0-00010101000000-000000000000
	activation-service.com/Service v0.0.0-00010101000000-000000000000
	activation-service.com/Types v0.0.0-00010101000000-000000000000
	github.com/go-redis/redis/v8 v8.11.5 // indirect
	github.com/joho/godotenv v1.5.1
	github.com/redis/go-redis/v9 v9.11.0 // indirect
	github.com/streadway/amqp v1.1.0 // indirect
)
