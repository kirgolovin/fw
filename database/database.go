package database

import (
	"fmt"
	"log/slog"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const (
	defaultMaxIdleConnections = 10
	defaultMaxConnections     = 20
)

type initConfig struct {
	logger           *slog.Logger
	traceServiceName string
}

type optFn func(c *initConfig)

func WithLogger(logger *slog.Logger) optFn {
	return func(c *initConfig) {
		c.logger = logger
	}
}

func WithTrace(serviceName string) optFn {
	return func(c *initConfig) {
		c.traceServiceName = serviceName
	}
}

func defaultInitConfig() initConfig {
	return initConfig{}
}

func InitDatabase(cfg Config, opt ...optFn) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.DBName,
		cfg.SSLMode,
	)
	initConf := defaultInitConfig()
	for _, fn := range opt {
		fn(&initConf)
	}

	gormConf := &gorm.Config{}
	if initConf.logger != nil {
		gormConf.Logger = SlogGormLogger{Logger: initConf.logger}
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConf)
	if err != nil {
		panic(fmt.Sprintf("Ошибка подключения к базе данных: %v", err))
	}

	// Add GORM tracing plugin
	if initConf.traceServiceName != "" {
		err = db.Use(NewTracer(initConf.traceServiceName))
		if err != nil {
			panic(fmt.Sprintf("Ошибка добавления плагина трассировки: %v", err))
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(fmt.Errorf("не удалось получить исходный экземпляр DB: %w", err))
	}

	// устанавливаем максимальный пул соединений
	var (
		maxConnections     = defaultMaxConnections
		maxIdleConnections = defaultMaxIdleConnections
	)

	if cfg.Pool.MaxIdleConnections > 0 {
		maxIdleConnections = cfg.Pool.MaxIdleConnections
	}
	if cfg.Pool.MaxConnections > 0 {
		maxConnections = cfg.Pool.MaxConnections
	}

	sqlDB.SetMaxOpenConns(maxConnections)
	sqlDB.SetMaxIdleConns(maxIdleConnections)

	return db
}
