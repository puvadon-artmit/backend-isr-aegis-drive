package repositories

import (
	"fmt"
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type ReviewRepositoryDB struct {
	db *gorm.DB
}

func NewReviewRepositoryDB(db *gorm.DB) ports.ReviewRepository {
	// if err := db.AutoMigrate(&domains.Review{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return ReviewRepositoryDB{db: db}
}

func (r ReviewRepositoryDB) CreateReview(review *domains.Review) error {
	return r.db.Create(&review).Error
}

func (r ReviewRepositoryDB) GetAllReviews() ([]domains.Review, error) {
	var reviews []domains.Review
	return reviews, r.db.Find(&reviews).Error
}

func (r ReviewRepositoryDB) UpdateReviews(ReviewID string, updatedFields map[string]interface{}) error {
	var Review domains.Review
	if err := r.db.First(&Review, "review_id = ?", ReviewID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Review).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r ReviewRepositoryDB) GetReviewByID(ReviewID string) (*domains.Review, error) {
	var Review domains.Review
	tx := r.db.First(&Review, "review_id = ?", ReviewID)

	if tx.Error != nil {
		if tx.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("review with ID %s not found", ReviewID)
		}
		return nil, tx.Error
	}

	return &Review, nil
}
