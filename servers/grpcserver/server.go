package grpcserver

import (
	"context"
	"errors"
	"net"

	"github.com/google/uuid"
	"github.com/kirgolovin/fw/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// RequestIDMetadataKey matches clients/grpcclient.RequestIDMetadataKey and HTTP gateways.
const RequestIDMetadataKey = "x-request-id"

// NewServer builds a *grpc.Server with common interceptors and limits from cfg.
// extra options are appended after built-in ones (TLS from cfg is applied first when paths are set).
func NewServer(cfg Config, extra ...grpc.ServerOption) (*grpc.Server, error) {
	var opts []grpc.ServerOption

	hasCert := cfg.TLSCertFile != ""
	hasKey := cfg.TLSKeyFile != ""
	if hasCert != hasKey {
		return nil, errors.New("grpcserver: TLSCertFile and TLSKeyFile must both be set or both empty")
	}
	if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
		creds, err := credentials.NewServerTLSFromFile(cfg.TLSCertFile, cfg.TLSKeyFile)
		if err != nil {
			return nil, err
		}
		opts = append(opts, grpc.Creds(creds))
	}

	if cfg.MaxRecvMsgSize > 0 {
		opts = append(opts, grpc.MaxRecvMsgSize(cfg.MaxRecvMsgSize))
	}
	if cfg.MaxSendMsgSize > 0 {
		opts = append(opts, grpc.MaxSendMsgSize(cfg.MaxSendMsgSize))
	}

	if cfg.MaxConnectionIdle > 0 || cfg.MaxConnectionAge > 0 || cfg.MaxConnectionAgeGrace > 0 {
		opts = append(opts, grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     cfg.MaxConnectionIdle,
			MaxConnectionAge:      cfg.MaxConnectionAge,
			MaxConnectionAgeGrace: cfg.MaxConnectionAgeGrace,
		}))
	}

	opts = append(opts,
		grpc.ChainUnaryInterceptor(
			recoveryUnaryInterceptor(!cfg.DisablePanicRecovery),
			incomingRequestIDUnaryInterceptor(cfg.PropagateIncomingRequestID),
		),
		grpc.ChainStreamInterceptor(
			recoveryStreamInterceptor(!cfg.DisablePanicRecovery),
			incomingRequestIDStreamInterceptor(cfg.PropagateIncomingRequestID),
		),
	)

	opts = append(opts, extra...)

	srv := grpc.NewServer(opts...)

	if cfg.EnableReflection {
		reflection.Register(srv)
	}

	return srv, nil
}

// Serve listens on cfg.Addr() and blocks until srv stops.
func Serve(cfg Config, srv *grpc.Server) error {
	lis, err := net.Listen("tcp", cfg.Addr())
	if err != nil {
		return err
	}
	return srv.Serve(lis)
}

func incomingRequestIDUnaryInterceptor(enable bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if !enable {
			return handler(ctx, req)
		}
		return handler(withIncomingRequestID(ctx), req)
	}
}

func incomingRequestIDStreamInterceptor(enable bool) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if !enable {
			return handler(srv, ss)
		}
		ctx := withIncomingRequestID(ss.Context())
		return handler(srv, &ctxServerStream{ServerStream: ss, ctx: ctx})
	}
}

func withIncomingRequestID(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return context.WithValue(ctx, utils.TraceID, uuid.NewString())
	}
	vals := md.Get(RequestIDMetadataKey)
	if len(vals) == 0 || vals[0] == "" {
		return context.WithValue(ctx, utils.TraceID, uuid.NewString())
	}
	return context.WithValue(ctx, utils.TraceID, vals[0])
}

type ctxServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *ctxServerStream) Context() context.Context {
	return w.ctx
}

func recoveryUnaryInterceptor(enable bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if !enable {
			return handler(ctx, req)
		}
		defer func() {
			if r := recover(); r != nil {
				err = status.Errorf(codes.Internal, "panic: %v", r)
			}
		}()
		return handler(ctx, req)
	}
}

func recoveryStreamInterceptor(enable bool) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
		if !enable {
			return handler(srv, ss)
		}
		defer func() {
			if r := recover(); r != nil {
				err = status.Errorf(codes.Internal, "panic: %v", r)
			}
		}()
		return handler(srv, ss)
	}
}
