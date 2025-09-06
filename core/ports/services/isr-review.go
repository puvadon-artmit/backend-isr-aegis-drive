package ports

import (
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	"io"
)

type ReviewService interface {
	CreateReview(req models.ReviewResp) error
	GetAllReviewsSevice() ([]models.ReviewReq, error)
	UploadSignedUrlProfileImage(fileName string, file io.Reader) (string, error)
	GetAllReviewAdminSevice() ([]models.ReviewReqAdmin, error)
	UpdateReview(ReviewID string, updatedFields map[string]interface{}) error
	DeleteOldImage(imageURL string) error
	GetReviewByID(reviewID string) (*domains.Review, error)
}
