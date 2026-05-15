package httpclient

import "time"

// Config describes defaults for an outbound HTTP client (go-resty).
type Config struct {
	BaseURL string `yaml:"base_url" env:"HTTP_CLIENT_BASE_URL"`

	Timeout time.Duration `yaml:"timeout" env:"HTTP_CLIENT_TIMEOUT"`

	RetryCount       int           `yaml:"retry_count" env:"HTTP_CLIENT_RETRY_COUNT"`
	RetryWaitTime    time.Duration `yaml:"retry_wait_time" env:"HTTP_CLIENT_RETRY_WAIT_TIME"`
	RetryMaxWaitTime time.Duration `yaml:"retry_max_wait_time" env:"HTTP_CLIENT_RETRY_MAX_WAIT_TIME"`

	// PropagateRequestID copies a non-empty id from context (utils.TraceID) into X-Request-Id.
	PropagateRequestID bool `yaml:"propagate_request_id" env:"HTTP_CLIENT_PROPAGATE_REQUEST_ID"`
}
