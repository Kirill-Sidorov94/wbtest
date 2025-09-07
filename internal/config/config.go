package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server server `mapstructure:"server"`
	DB     db     `mapstructure:"db"`
	Kafka  kafka  `mapstructure:"kafka"`
	Redis  redis  `mapstructure:"redis"`
}

type server struct {
	Port string `mapstructure:"port"`
}

type db struct {
	DSN string `mapstructure:"dsn"`
}

type kafka struct {
	BrokersUri string `mapstructure:"brokers_uri"`
}

type redis struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

func New() (*Config, error) {
	v := viper.New()
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.SetTypeByDefaultValue(true)
	v.SetDefault("server.port", ":8080")
	v.SetDefault("db.dsn", "")
	v.SetDefault("kafka.brokers_uri", "localhost:9092")
	v.SetDefault("redis.addr", "localhost:6379")
	v.SetDefault("redis.password", "")

	var config Config
	err := v.Unmarshal(&config)
	if err != nil {
		return nil, fmt.Errorf("config.New(): unmarshal viper stuct: %w", err)
	}

	return &config, nil
}
