package config

type Config struct {
	RECEIVE_PORT        int `env:"RECEIVE_PORT,required"`
	METRICS_SERVER_PORT int `env:"METRICS_SERVER_PORT,required"`

	KAFKA_TOPIC   string `env:"KAFKA_TOPIC,required"`
	KAFKA_ADDRESS string `env:"KAFKA_ADDRESS,required"`
}
