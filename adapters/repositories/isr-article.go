package repositories

import (
	"fmt"
	"go-hexagonal-architecture/core/domains"
	ports "go-hexagonal-architecture/core/ports/repositories"

	"gorm.io/gorm"
)

type ArticlesRepositoryDB struct {
	db *gorm.DB
}

func NewArticlesRepositoryDB(db *gorm.DB) ports.ArticleRepository {
	// if err := db.AutoMigrate(&domains.Article{}, &domains.ContentArticle{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }

	return ArticlesRepositoryDB{db: db}
}

func (r ArticlesRepositoryDB) CreateArticles(Article *domains.Article) error {
	return r.db.Create(&Article).Error
}

func (r ArticlesRepositoryDB) CreateArticlesContent(Article *domains.ContentArticle) error {
	return r.db.Create(&Article).Error
}

func (r ArticlesRepositoryDB) GetContentByIDRepository(articleID string) (*domains.ContentArticle, error) {
	var article domains.ContentArticle

	tx := r.db.First(&article, "article_id = ?", articleID)

	if tx.Error != nil {
		if tx.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("article with ID %s not found", articleID)
		}
		return nil, tx.Error
	}

	return &article, nil
}

func (r ArticlesRepositoryDB) UpdateContentByIDRepository(articleID string, newContentText string) error {
	var article domains.ContentArticle

	tx := r.db.First(&article, "article_id = ?", articleID)

	if tx.Error != nil {
		if tx.Error == gorm.ErrRecordNotFound {
			return fmt.Errorf("article with ID %s not found", articleID)
		}
		return tx.Error
	}

	article.ContentText = newContentText

	if err := r.db.Save(&article).Error; err != nil {
		return err
	}

	return nil
}

func (r ArticlesRepositoryDB) GetAllArticles() ([]domains.Article, error) {
	isr := []domains.Article{}
	tx := r.db.Find(&isr)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return isr, nil
}

func (r ArticlesRepositoryDB) GetArticlesByType(articleType string, page int) ([]domains.Article, error) {
	var articles []domains.Article
	limit := 6
	offset := (page - 1) * limit
	tx := r.db.Where("article_type = ?", articleType).Limit(limit).Offset(offset).Find(&articles)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return articles, nil
}

func (r ArticlesRepositoryDB) GetArticlesByTypeName(articleType string) ([]domains.Article, error) {
	var articles []domains.Article
	tx := r.db.Where("article_type = ?", articleType).Find(&articles)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return articles, nil
}

func (r ArticlesRepositoryDB) GetArticlesByArticleName(ArticleName string) ([]domains.Article, error) {
	var articles []domains.Article

	tx := r.db.Where("article_name = ?", ArticleName).
		Preload("Contents").
		Find(&articles)

	if tx.Error != nil {
		return nil, tx.Error
	}
	return articles, nil
}

func (r ArticlesRepositoryDB) CountArticlesByType(articleType string) (int64, error) {
	var count int64
	tx := r.db.Model(&domains.Article{}).Where("article_type = ?", articleType).Count(&count)
	if tx.Error != nil {
		return 0, tx.Error
	}
	return count, nil
}

func (r ArticlesRepositoryDB) UpdateArticle(articleID string, updatedFields map[string]interface{}) error {
	var article domains.Article
	if err := r.db.First(&article, "article_id = ?", articleID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&article).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r ArticlesRepositoryDB) GetArticleByID(articleID string) (*domains.Article, error) {
	var article domains.Article
	tx := r.db.Preload("Contents").First(&article, "article_id = ?", articleID)

	if tx.Error != nil {
		if tx.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("article with ID %s not found", articleID)
		}
		return nil, tx.Error
	}

	return &article, nil
}
