package ports

import "go-hexagonal-architecture/core/domains"

type ArticleRepository interface {
	CreateArticles(Article *domains.Article) error
	GetAllArticles() ([]domains.Article, error)
	GetArticlesByType(articleType string, page int) ([]domains.Article, error)
	CountArticlesByType(articleType string) (int64, error)
	CreateArticlesContent(Article *domains.ContentArticle) error
	GetArticlesByArticleName(ArticleName string) ([]domains.Article, error)
	UpdateArticle(articleID string, updatedFields map[string]interface{}) error
	GetArticleByID(articleID string) (*domains.Article, error)
	GetArticlesByTypeName(articleType string) ([]domains.Article, error)
	GetContentByIDRepository(articleID string) (*domains.ContentArticle, error)
	UpdateContentByIDRepository(articleID string, newContentText string) error
}
