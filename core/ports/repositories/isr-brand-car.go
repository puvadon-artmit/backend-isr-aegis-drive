package ports

import "go-hexagonal-architecture/core/domains"

type Brand_CarRepository interface {
	CreateBrand_Car(Brand_Car *domains.Brand_Car) error
	GetAll() ([]domains.Brand_Car, error)
	GetByTypeCar(typeCar string) ([]domains.Brand_Car, error)
}
