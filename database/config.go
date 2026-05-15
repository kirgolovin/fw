package database

type PoolConfig struct {
	MaxIdleConnections int `yaml:"max_idle_connections" env:"DATABASE_POOL_MAX_IDLE_CONNECTIONS" env-default:"10"`
	MaxConnections     int `yaml:"max_connections" env:"DATABASE_POOL_MAX_CONNECTIONS" env-default:"20"`
}

type Config struct {
	Host     string     `yaml:"host" env:"DATABASE_HOST"`
	Port     string     `yaml:"port" env:"DATABASE_PORT"`
	User     string     `yaml:"user" env:"DATABASE_USER"`
	Password string     `yaml:"password" env:"DATABASE_PASSWORD"`
	DBName   string     `yaml:"db_name" env:"DATABASE_DB_NAME"`
	SSLMode  string     `yaml:"ssl_mode" env:"DATABASE_SSL_MODE"`
	Pool     PoolConfig `yaml:"pool_config"`
}
