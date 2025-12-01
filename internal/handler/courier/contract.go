package courier

import (
	"context"
	"github.com/Avito-courses/hw-solution1-3/internal/model/courier"
)

type serviceCourier interface {
	GetCourier(ctx context.Context, id int) (*courier.Courier, error)
	GetAllCouriers(ctx context.Context) ([]courier.Courier, error)
	CreateCourier(ctx context.Context, req courier.Courier) (int, error)
	UpdateCourier(ctx context.Context, req courier.Courier) error
}
