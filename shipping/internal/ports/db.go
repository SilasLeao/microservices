package ports

import "github.com/SilasLeao/microservices/shipping/internal/application/core/domain"

type DBPort interface {
	Save(*domain.Shipping) error
}
