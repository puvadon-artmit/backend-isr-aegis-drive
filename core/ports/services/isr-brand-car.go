package ports

import (
	"go-hexagonal-architecture/core/models"
	"io"
)

type Brand_CarService interface {
	GetAllBrand_Car() ([]models.Brand_CarReq, error)
	CreateBrand_Car(req models.Brand_CarResp) error
	UploadSignedUrlBrand_CarImage(fileName string, file io.Reader) (string, error)
	GetBrand_CarByType(typeCar string) ([]models.Brand_CarReq, error)
}
