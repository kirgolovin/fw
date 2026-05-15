package grpcclient

import "time"

// Config describes how to dial a gRPC server (google.golang.org/grpc).
type Config struct {
	// Target is passed to grpc.NewClient, e.g. "dns:///api.example.com:443" or "localhost:50051".
	Target string `yaml:"target" env:"GRPC_CLIENT_TARGET"`

	// Insecure uses plaintext credentials (typical for local dev only).
	Insecure bool `yaml:"insecure" env:"GRPC_CLIENT_INSECURE"`

	// ServerName sets TLS ServerName when Insecure is false (SNI / cert validation).
	ServerName string `yaml:"server_name" env:"GRPC_CLIENT_SERVER_NAME"`

	// Authority sets :authority pseudo-header (optional).
	Authority string `yaml:"authority" env:"GRPC_CLIENT_AUTHORITY"`

	// PropagateRequestID copies a non-empty id from context (utils.TraceID) into outgoing metadata "x-request-id".
	PropagateRequestID bool `yaml:"propagate_request_id" env:"GRPC_CLIENT_PROPAGATE_REQUEST_ID"`

	// MaxCallRecvMsgSize / MaxCallSendMsgSize are bytes; 0 keeps gRPC defaults.
	MaxCallRecvMsgSize int `yaml:"max_call_recv_msg_size" env:"GRPC_CLIENT_MAX_CALL_RECV_MSG_SIZE"`
	MaxCallSendMsgSize int `yaml:"max_call_send_msg_size" env:"GRPC_CLIENT_MAX_CALL_SEND_MSG_SIZE"`

	// DefaultCallTimeout applies to unary RPCs only when ctx has no deadline (0 = disabled).
	// Streaming RPCs need an explicit context deadline; they are not wrapped automatically.
	DefaultCallTimeout time.Duration `yaml:"default_call_timeout" env:"GRPC_CLIENT_DEFAULT_CALL_TIMEOUT"`
}
