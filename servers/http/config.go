package http

import "time"

type Config struct {
	Host         string        `yaml:"host" env:"SERVER_HTTP_HOST"`
	Port         string        `yaml:"port" env:"SERVER_HTTP_PORT"`
	ReadTimeout  time.Duration `yaml:"read_timeout" env:"SERVER_HTTP_READ_TIMEOUT"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"SERVER_HTTP_WRITE_TIMEOUT"`
	IdleTimeout  time.Duration `yaml:"idle_timeout" env:"SERVER_HTTP_IDLE_TIMEOUT"`
}
