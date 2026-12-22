package interceptor

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func Readiness(ready func() bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		switch info.FullMethod {
		case healthpb.Health_Check_FullMethodName, healthpb.Health_List_FullMethodName:
			return handler(ctx, req)
		}

		if !ready() {
			return nil, status.Error(codes.Unavailable, "service unavailable")
		}

		return handler(ctx, req)
	}
}
