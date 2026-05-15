package httpclient

import (
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/kirgolovin/fw/utils"
)

// RequestIDHeader matches trace.HeaderTraceID for cross-service correlation.
const RequestIDHeader = "X-Request-Id"

func applyDefaults(cfg *Config) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.RetryCount == 0 {
		cfg.RetryCount = 3
	}
	if cfg.RetryWaitTime == 0 {
		cfg.RetryWaitTime = time.Second
	}
	if cfg.RetryMaxWaitTime == 0 {
		cfg.RetryMaxWaitTime = 5 * time.Second
	}
}

// New returns a resty.Client configured from cfg. Zero fields get sane defaults.
func New(cfg Config) *resty.Client {
	applyDefaults(&cfg)

	c := resty.New().
		SetBaseURL(cfg.BaseURL).
		SetTimeout(cfg.Timeout).
		SetRetryCount(cfg.RetryCount).
		SetRetryWaitTime(cfg.RetryWaitTime).
		SetRetryMaxWaitTime(cfg.RetryMaxWaitTime).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			return r.StatusCode() == http.StatusTooManyRequests ||
				r.StatusCode() >= http.StatusInternalServerError
		})

	if cfg.PropagateRequestID {
		c.OnBeforeRequest(func(_ *resty.Client, r *resty.Request) error {
			if id := utils.GetReqID(r.Context()); id != "" {
				r.SetHeader(RequestIDHeader, id)
			}
			return nil
		})
	}

	return c
}
