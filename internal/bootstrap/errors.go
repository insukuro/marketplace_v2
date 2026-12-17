package bootstrap

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/insukuro/marketplace_v2/internal/models"
	orderservice "github.com/insukuro/marketplace_v2/internal/services/order_service"
)

func handleError(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	response, err := handler(ctx, req)
	if err == nil {
		return response, nil
	}
	mapped := rpcError(err)
	if status.Code(mapped) == codes.Internal {
		log.Printf("%s: %v", info.FullMethod, err)
	}
	return nil, mapped
}

func rpcError(err error) error {
	if _, ok := status.FromError(err); ok {
		return err
	}
	var validation models.ValidationError
	switch {
	case errors.As(err, &validation):
		return status.Error(codes.InvalidArgument, validation.Error())
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, orderservice.ErrOrderNotFound):
		return status.Error(codes.NotFound, "Запись не найдена")
	case errors.Is(err, models.ErrNotEnoughStock), errors.Is(err, models.ErrReservationConflict), errors.Is(err, orderservice.ErrStockUnavailable):
		return status.Error(codes.Aborted, err.Error())
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return status.FromContextError(err).Err()
	default:
		return status.Error(codes.Internal, "Внутренняя ошибка сервиса")
	}
}
