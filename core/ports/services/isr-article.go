package ports

import (
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	"io"
)

type ArticleService interface {
	GetAllInsuranceCompanies() ([]models.ArticleReq, error)
	CreateArticle(req models.ArticleResp) error
	UploadSignedUrlArticleImage(fileName string, file io.Reader) (string, error)
	GetArticlesByType(articleType string, page int) ([]models.ArticleReq, error)
	CountArticlesByType(articleType string) (int64, error)
	CreateContentArticle(req models.ContentArticleResp) error
	GetArticlesByArticleName(articleName string) ([]models.ArticleContentReq, error)
	DeleteOldImage(imageURL string) error
	GetArticleByID(articleID string) (*domains.Article, error)
	UpdateArticle(articleID string, updatedFields map[string]interface{}) error
	GetArticlesByTypeNameService(articleType string) ([]models.ArticleReq, error)
	GetArticleConfigNames() ([]string, error)
	GetAllArticleAdmin() ([]models.ArticleReq, error)
	GetContentByIDService(articleID string) (*domains.ContentArticle, error)
	UpdateContentByIDService(articleID string, newContentText string) error
}
