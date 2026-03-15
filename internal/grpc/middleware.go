package grpc

import (
	"context"
	"github.com/flastors/gw-exchanger/pkg/logging"
	reqid "github.com/flastors/gw-exchanger/pkg/utils/request_id"
	"time"

	"google.golang.org/grpc"
)

func UnaryLoggerInterceptor(logger *logging.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		// Проверяем, не передан ли request_id от клиента
		reqID := reqid.FromContext(ctx)
		if reqID == "" {
			ctx, reqID = reqid.NewContext(ctx)
		}

		// Логируем начало запроса с request_id
		logger.InfoWithReqID(ctx, "gRPC request started",
			"method", info.FullMethod,
		)
		timeStart := time.Now()
		resp, err := handler(ctx, req)

		// Логируем завершение
		if err != nil {
			logger.ErrorWithReqID(ctx, "gRPC request failed", err,
				"method", info.FullMethod,
				"duration_ms", time.Since(timeStart).Milliseconds(),
			)
		} else {
			logger.InfoWithReqID(ctx, "gRPC request completed",
				"method", info.FullMethod,
				"duration_ms", time.Since(timeStart).Milliseconds(),
			)
		}

		return resp, err
	}
}
