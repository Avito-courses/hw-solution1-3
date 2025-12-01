package courier

import (
	"github.com/Avito-courses/hw-solution1-3/internal/model/courier"
)

func (r CreateRequest) ToModel() courier.Courier {
	return courier.Courier{
		Name:   r.Name,
		Phone:  r.Phone,
		Status: courier.CourierStatus(r.Status),
	}
}

func (r UpdateRequest) ToModel() courier.Courier {
	return courier.Courier{
		ID:     r.ID,
		Name:   r.Name,
		Phone:  r.Phone,
		Status: courier.CourierStatus(r.Status),
	}
}

func ModelToResponse(courier courier.Courier) Courier {
	return Courier{
		ID:     courier.ID,
		Name:   courier.Name,
		Phone:  courier.Phone,
		Status: string(courier.Status),
	}
}
