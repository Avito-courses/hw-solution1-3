package courier

import (
	"context"
	"github.com/Avito-courses/hw-solution1-3/internal/model/courier"
)

type Service struct {
	repo courierRepository
}

func NewCourierService(repo courierRepository) *Service {
	return &Service{repo}
}

// GetCourier возвращает курьера по ID
func (s *Service) GetCourier(ctx context.Context, id int) (*courier.Courier, error) {
	return s.repo.GetByID(ctx, id)
}

// GetAllCouriers возвращает всех курьеров
func (s *Service) GetAllCouriers(ctx context.Context) ([]courier.Courier, error) {
	return s.repo.GetAll(ctx)
}

// CreateCourier создает нового курьера
func (s *Service) CreateCourier(ctx context.Context, courier courier.Courier) (int, error) {
	return s.repo.Create(ctx, courier)
}

// UpdateCourier обновляет данные курьера
func (s *Service) UpdateCourier(ctx context.Context, courier courier.Courier) error {
	return s.repo.Update(ctx, courier)
}

// DeleteCourier удаляет курьера
func (s *Service) DeleteCourier(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
