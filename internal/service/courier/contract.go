package courier

import (
	"context"
	"github.com/Avito-courses/hw-solution1-3/internal/model/courier"
)

type courierRepository interface {
	Create(ctx context.Context, courier courier.Courier) (int, error)
	Update(ctx context.Context, courier courier.Courier) error
	GetAll(ctx context.Context) ([]courier.Courier, error)
	GetByID(ctx context.Context, id int) (*courier.Courier, error)
	Delete(ctx context.Context, id int) error
}
