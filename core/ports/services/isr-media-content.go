package ports

import (
	"go-hexagonal-architecture/core/models"
	"io"
)

type MediaContentService interface {
	GetAllMediaContentService() ([]models.MediaContentReq, error)
	CreateMediaContentService(req models.MediaContentResp) error
	UploadSignedUrlMediaContentImage(fileName string, file io.Reader) (string, error)
}
