package trace

// Config
// Конфиг трассировки, если в дальнейшем необходим еще один провайдер,
// его тут можно будет добавить
type Config struct {
	Jaeger Jaeger `yaml:"jaeger"`
}

type Jaeger struct {
	Host     string `yaml:"host" env:"TRACE_JAEGER_HOST"`
	Port     string `yaml:"port" env:"TRACE_JAEGER_PORT"`
	IsEnable bool   `yaml:"is_enable" env:"TRACE_JAEGER_IS_ENABLE"`
}
