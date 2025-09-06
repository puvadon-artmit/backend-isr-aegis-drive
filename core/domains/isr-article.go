package domains

import (
	"time"

	"gorm.io/gorm"
)

type Article struct {
	ArticleID    string `gorm:"type:uuid;primaryKey"`
	ArticleName  string
	ArticleImage string
	ArticleType  string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
	Contents     []ContentArticle `gorm:"foreignKey:ArticleID"`
}

type ContentArticle struct {
	ContentArticleID string `gorm:"type:uuid;primaryKey"`
	ArticleID        string `gorm:"type:uuid"`
	ContentText      string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt
}
