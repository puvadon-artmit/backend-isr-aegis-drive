package models

type ArticleResp struct {
	ArticleID    string
	ArticleName  string
	ArticleType  string
	ArticleImage string
	CreatedAt    string
	Status       string
}

type ArticleReq struct {
	ArticleID    string
	ArticleName  string
	ArticleType  string
	ArticleImage string
	CreatedAt    string
	Status       string
}

type ArticleContentReq struct {
	ArticleName  string
	ArticleType  string
	ArticleImage string
	CreatedAt    string
	Contents     []string
}

type ContentArticleResp struct {
	ContentArticleID string
	ArticleID        string
	ContentText      string
	CreatedAt        string
	UpdatedAt        string
	DeletedAt        string
}

type UpdateArticleRequest struct {
	ArticleName  string `json:"article_name,omitempty"`
	ArticleImage string `json:"article_image,omitempty"`
	ArticleType  string `json:"article_type,omitempty"`
	Status       string `json:"status,omitempty"`
}
