package grpcclient

import (
	"context"
	"crypto/tls"
	"errors"
	"time"

	"github.com/kirgolovin/fw/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// RequestIDMetadataKey matches HTTP X-Request-Id for gateways and logs.
const RequestIDMetadataKey = "x-request-id"

func transportCreds(cfg *Config) (grpc.DialOption, error) {
	if cfg.Insecure {
		return grpc.WithTransportCredentials(insecure.NewCredentials()), nil
	}
	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	if cfg.ServerName != "" {
		tlsCfg.ServerName = cfg.ServerName
	}
	return grpc.WithTransportCredentials(credentials.NewTLS(tlsCfg)), nil
}

func requestIDUnaryClientInterceptor(propagate bool) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if !propagate {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		id := utils.GetReqID(ctx)
		if id == "" {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			md = metadata.Pairs(RequestIDMetadataKey, id)
		} else {
			md = md.Copy()
			md.Set(RequestIDMetadataKey, id)
		}
		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func requestIDStreamClientInterceptor(propagate bool) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		if !propagate {
			return streamer(ctx, desc, cc, method, opts...)
		}
		id := utils.GetReqID(ctx)
		if id == "" {
			return streamer(ctx, desc, cc, method, opts...)
		}
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			md = metadata.Pairs(RequestIDMetadataKey, id)
		} else {
			md = md.Copy()
			md.Set(RequestIDMetadataKey, id)
		}
		ctx = metadata.NewOutgoingContext(ctx, md)
		return streamer(ctx, desc, cc, method, opts...)
	}
}

func defaultTimeoutUnaryInterceptor(d time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if d <= 0 {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		if _, hasDeadline := ctx.Deadline(); hasDeadline {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d)
		defer cancel()
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// NewConn returns a grpc.ClientConn for cfg.Target. extra opts are appended after built-in options.
func NewConn(cfg Config, extra ...grpc.DialOption) (*grpc.ClientConn, error) {
	if cfg.Target == "" {
		return nil, errors.New("grpcclient: empty Target")
	}

	tc, err := transportCreds(&cfg)
	if err != nil {
		return nil, err
	}

	var opts []grpc.DialOption
	opts = append(opts, tc)

	if cfg.Authority != "" {
		opts = append(opts, grpc.WithAuthority(cfg.Authority))
	}

	var callOpts []grpc.CallOption
	if cfg.MaxCallRecvMsgSize > 0 {
		callOpts = append(callOpts, grpc.MaxCallRecvMsgSize(cfg.MaxCallRecvMsgSize))
	}
	if cfg.MaxCallSendMsgSize > 0 {
		callOpts = append(callOpts, grpc.MaxCallSendMsgSize(cfg.MaxCallSendMsgSize))
	}
	if len(callOpts) > 0 {
		opts = append(opts, grpc.WithDefaultCallOptions(callOpts...))
	}

	opts = append(opts,
		grpc.WithChainUnaryInterceptor(
			defaultTimeoutUnaryInterceptor(cfg.DefaultCallTimeout),
			requestIDUnaryClientInterceptor(cfg.PropagateRequestID),
		),
		grpc.WithChainStreamInterceptor(
			requestIDStreamClientInterceptor(cfg.PropagateRequestID),
		),
	)

	opts = append(opts, extra...)

	return grpc.NewClient(cfg.Target, opts...)
}
