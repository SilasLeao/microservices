package api

import (
	"github.com/SilasLeao/microservices/shipping/internal/application/core/domain"
	"github.com/SilasLeao/microservices/shipping/internal/ports"
)

type Application struct {
	db ports.DBPort
}

func NewApplication(db ports.DBPort) *Application {
	return &Application{db: db}
}

func (a *Application) CreateShipping(shipping domain.Shipping) (int32, error) {
	err := a.db.Save(&shipping)
	if err != nil {
		return 0, err
	}
	return shipping.DeliveryDays(), nil
}
