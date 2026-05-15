package grpcserver

import (
	"net"
	"time"
)

// Config describes a listening gRPC server (google.golang.org/grpc).
type Config struct {
	Host string `yaml:"host" env:"SERVER_GRPC_HOST"`
	Port string `yaml:"port" env:"SERVER_GRPC_PORT"`

	// MaxRecvMsgSize / MaxSendMsgSize in bytes; 0 keeps gRPC defaults.
	MaxRecvMsgSize int `yaml:"max_recv_msg_size" env:"SERVER_GRPC_MAX_RECV_MSG_SIZE"`
	MaxSendMsgSize int `yaml:"max_send_msg_size" env:"SERVER_GRPC_MAX_SEND_MSG_SIZE"`

	// MaxConnectionIdle / MaxConnectionAge / MaxConnectionAgeGrace are optional (0 = disabled).
	MaxConnectionIdle     time.Duration `yaml:"max_connection_idle" env:"SERVER_GRPC_MAX_CONNECTION_IDLE"`
	MaxConnectionAge      time.Duration `yaml:"max_connection_age" env:"SERVER_GRPC_MAX_CONNECTION_AGE"`
	MaxConnectionAgeGrace time.Duration `yaml:"max_connection_age_grace" env:"SERVER_GRPC_MAX_CONNECTION_AGE_GRACE"`

	// EnableReflection registers gRPC reflection (handy for grpcurl / dev; avoid in untrusted prod).
	EnableReflection bool `yaml:"enable_reflection" env:"SERVER_GRPC_ENABLE_REFLECTION"`

	// PropagateIncomingRequestID reads "x-request-id" metadata (or generates one) into context (utils.TraceID).
	PropagateIncomingRequestID bool `yaml:"propagate_incoming_request_id" env:"SERVER_GRPC_PROPAGATE_INCOMING_REQUEST_ID"`

	// DisablePanicRecovery turns off the recover interceptor (default: recovery enabled).
	DisablePanicRecovery bool `yaml:"disable_panic_recovery" env:"SERVER_GRPC_DISABLE_PANIC_RECOVERY"`

	// TLSCertFile / TLSKeyFile enable TLS when both are non-empty.
	TLSCertFile string `yaml:"tls_cert_file" env:"SERVER_GRPC_TLS_CERT_FILE"`
	TLSKeyFile  string `yaml:"tls_key_file" env:"SERVER_GRPC_TLS_KEY_FILE"`
}

// Addr returns host:port for net.Listen. Empty Host becomes "0.0.0.0", empty Port "50051".
func (c Config) Addr() string {
	host := c.Host
	if host == "" {
		host = "0.0.0.0"
	}
	port := c.Port
	if port == "" {
		port = "50051"
	}
	return net.JoinHostPort(host, port)
}
