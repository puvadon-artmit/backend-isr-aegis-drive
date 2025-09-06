package ports

import "go-hexagonal-architecture/core/domains"

type ReviewRepository interface {
	CreateReview(review *domains.Review) error
	GetAllReviews() ([]domains.Review, error)
	UpdateReviews(ReviewID string, updatedFields map[string]interface{}) error
	GetReviewByID(ReviewID string) (*domains.Review, error)
}
