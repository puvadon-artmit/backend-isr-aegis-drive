package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	ports "go-hexagonal-architecture/core/ports/repositories"
	servicesports "go-hexagonal-architecture/core/ports/services"
	"go-hexagonal-architecture/logs"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
)

type ArticleService struct {
	isrcompanyRepo ports.ArticleRepository
	minioClient    *minio.Client
}

func NewArticleService(isrcompanyRepo ports.ArticleRepository) servicesports.ArticleService {
	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	return &ArticleService{
		isrcompanyRepo: isrcompanyRepo,
		minioClient:    minioClient,
	}
}

func (s *ArticleService) GenerateSignedUrl(filePath string) (string, error) {

	expires := time.Hour * 99

	signedURL, err := s.minioClient.PresignedGetObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL.String(), nil
}

func (s *ArticleService) GetAllInsuranceCompanies() ([]models.ArticleReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetAllArticles()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.ArticleReq

	for _, domainRequest := range domainRequests {
		if domainRequest.Status == "Disable" {
			continue
		}

		signedUrl, err := s.GenerateSignedUrl(domainRequest.ArticleImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for article image")
		}

		request := models.ArticleReq{
			ArticleID:    domainRequest.ArticleID,
			ArticleName:  domainRequest.ArticleName,
			ArticleType:  domainRequest.ArticleType,
			ArticleImage: signedUrl,
			CreatedAt:    domainRequest.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}

// func (s *ArticleService) GetAllInsuranceCompanies() ([]models.ArticleReq, error) {
// 	domainRequests, err := s.isrcompanyRepo.GetAllArticles()
// 	if err != nil {
// 		logs.Error(err)
// 		return nil, errors.New("failed to get all insurance companies")
// 	}

// 	var requests []models.ArticleReq
// 	imageUrlTemplate := viper.GetString("aws.endpoint_url")

// 	for _, domainRequest := range domainRequests {
// 		imageUrl := fmt.Sprintf(imageUrlTemplate,
// 			viper.GetString("aws.bucket_name"),
// 			domainRequest.ArticleImage)

// 		request := models.ArticleReq{
// 			ArticleName:  domainRequest.ArticleName,
// 			ArticleType:  domainRequest.ArticleType,
// 			ArticleImage: imageUrl,
// 			CreatedAt:    domainRequest.CreatedAt.Format(time.RFC3339),
// 		}
// 		requests = append(requests, request)
// 	}

// 	return requests, nil
// }

func (s *ArticleService) CreateArticle(req models.ArticleResp) error {
	newID := uuid.New()

	domainISR := domains.Article{
		ArticleID:    newID.String(),
		ArticleName:  req.ArticleName,
		ArticleType:  req.ArticleType,
		ArticleImage: req.ArticleImage,
		Status:       "Activate",
	}

	err := s.isrcompanyRepo.CreateArticles(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance company: %w", err)
	}

	return nil
}

func (s *ArticleService) CreateContentArticle(req models.ContentArticleResp) error {
	newID := uuid.New()
	domainISR := domains.ContentArticle{
		ContentArticleID: newID.String(),
		ArticleID:        req.ArticleID,
		ContentText:      req.ContentText,
	}
	err := s.isrcompanyRepo.CreateArticlesContent(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance company: %w", err)
	}

	return nil
}

// func (s *ArticleService) GetArticlesByType(articleType string, page int) ([]models.ArticleReq, error) {
// 	articles, err := s.isrcompanyRepo.GetArticlesByType(articleType, page)
// 	if err != nil {
// 		return nil, err
// 	}

// 	var requests []models.ArticleReq
// 	imageUrlTemplate := viper.GetString("aws.endpoint_url")

// 	for _, article := range articles {
// 		imageUrl := fmt.Sprintf(imageUrlTemplate,
// 			viper.GetString("aws.bucket_name"),
// 			article.ArticleImage)

// 		request := models.ArticleReq{
// 			ArticleName:  article.ArticleName,
// 			ArticleType:  article.ArticleType,
// 			ArticleImage: imageUrl,
// 			CreatedAt:    article.CreatedAt.Format(time.RFC3339),
// 		}
// 		requests = append(requests, request)
// 	}

// 	return requests, nil
// }

func (s *ArticleService) GetArticlesByType(articleType string, page int) ([]models.ArticleReq, error) {
	articles, err := s.isrcompanyRepo.GetArticlesByType(articleType, page)
	if err != nil {
		return nil, err
	}

	var requests []models.ArticleReq
	for _, article := range articles {
		if article.Status == "Disable" {
			continue
		}

		signedUrl, err := s.GenerateSignedUrl(article.ArticleImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for article image")
		}

		request := models.ArticleReq{
			ArticleName:  article.ArticleName,
			ArticleType:  article.ArticleType,
			ArticleImage: signedUrl,
			Status:       article.Status,
			CreatedAt:    article.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *ArticleService) GetArticlesByTypeNameService(articleType string) ([]models.ArticleReq, error) {
	articles, err := s.isrcompanyRepo.GetArticlesByTypeName(articleType)
	if err != nil {
		return nil, err
	}

	var requests []models.ArticleReq
	for _, article := range articles {
		// ตรวจสอบสถานะก่อนสร้าง signed URL
		if article.Status == "Disable" {
			continue // ข้ามบทความที่มีสถานะ Disable
		}

		signedUrl, err := s.GenerateSignedUrl(article.ArticleImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for article image")
		}

		request := models.ArticleReq{
			ArticleName:  article.ArticleName,
			ArticleType:  article.ArticleType,
			ArticleImage: signedUrl,
			CreatedAt:    article.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *ArticleService) GetArticleByID(articleID string) (*domains.Article, error) {
	article, err := s.isrcompanyRepo.GetArticleByID(articleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get article: %w", err)
	}
	return article, nil
}

func (s *ArticleService) GetContentByIDService(articleID string) (*domains.ContentArticle, error) {
	article, err := s.isrcompanyRepo.GetContentByIDRepository(articleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get article: %w", err)
	}
	return article, nil
}

func (s *ArticleService) UpdateContentByIDService(articleID string, newContentText string) error {
	article, err := s.isrcompanyRepo.GetContentByIDRepository(articleID)
	if err != nil {
		return fmt.Errorf("failed to get article: %w", err)
	}

	if article.ContentText == newContentText {
		return nil
	}

	err = s.isrcompanyRepo.UpdateContentByIDRepository(articleID, newContentText)
	if err != nil {
		return fmt.Errorf("failed to update article: %w", err)
	}

	return nil
}

// func (s *ArticleService) GetArticlesByArticleName(articleName string) ([]models.ArticleContentReq, error) {
// 	articles, err := s.isrcompanyRepo.GetArticlesByArticleName(articleName)
// 	if err != nil {
// 		return nil, err
// 	}

// 	var requests []models.ArticleContentReq
// 	imageUrlTemplate := viper.GetString("aws.endpoint_url")

// 	for _, article := range articles {
// 		imageUrl := fmt.Sprintf(imageUrlTemplate,
// 			viper.GetString("aws.bucket_name"),
// 			article.ArticleImage)

// 		contentTexts := []string{}
// 		for _, content := range article.Contents {
// 			textWithoutImages := content.ContentText
// 			matches := regexp.MustCompile(`!\[Image \d+\]\((ISR/Article/[^\)]+)\)`).FindAllStringSubmatch(textWithoutImages, -1)

// 			for _, match := range matches {
// 				imagePath := match[1]
// 				fmt.Printf("Found image path: %s\n", imagePath)

// 				contentImageUrl := fmt.Sprintf(imageUrlTemplate,
// 					viper.GetString("aws.bucket_name"),
// 					imagePath)

// 				textWithoutImages = strings.Replace(textWithoutImages, match[0], fmt.Sprintf("![Image](%s)", contentImageUrl), 1)
// 			}

// 			contentTexts = append(contentTexts, textWithoutImages)
// 		}

// 		req := models.ArticleContentReq{
// 			ArticleName:  article.ArticleName,
// 			ArticleType:  article.ArticleType,
// 			ArticleImage: imageUrl,
// 			CreatedAt:    article.CreatedAt.Format(time.RFC3339),
// 			Contents:     contentTexts,
// 		}
// 		requests = append(requests, req)
// 	}

// 	return requests, nil
// }

func (s *ArticleService) GetArticlesByArticleName(articleName string) ([]models.ArticleContentReq, error) {
	articles, err := s.isrcompanyRepo.GetArticlesByArticleName(articleName)
	if err != nil {
		return nil, err
	}

	var requests []models.ArticleContentReq
	for _, article := range articles {
		signedUrl, err := s.GenerateSignedUrl(article.ArticleImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for article image")
		}

		contentTexts := []string{}
		for _, content := range article.Contents {
			textWithoutImages := content.ContentText

			// แทนที่ '\[' เป็น '[' และ '\]' เป็น ']'
			textWithoutImages = strings.Replace(textWithoutImages, "\\[", "[", -1)
			textWithoutImages = strings.Replace(textWithoutImages, "\\]", "]", -1)

			// แทนที่ '1\' เป็น '1'
			textWithoutImages = regexp.MustCompile(`(\d+)\\`).ReplaceAllString(textWithoutImages, "$1")

			// Regular Expression
			matches := regexp.MustCompile(`!\[Image \d+\]\((ISR/MediaContent/2024/content/[^\)]+(?:_[^\)]+)?)\)`).FindAllStringSubmatch(textWithoutImages, -1)
			if len(matches) == 0 {
				fmt.Println("No matches found.")
			} else {
				for _, match := range matches {
					fmt.Printf("Found image path: %s\n", match[1])
				}
			}

			// ทำการแทนที่ข้อความ
			for _, match := range matches {
				imagePath := match[1]
				fmt.Printf("Found image path: %s\n", imagePath)

				contentSignedUrl, err := s.GenerateSignedUrl(imagePath)
				if err != nil {
					logs.Error(err)
					return nil, errors.New("failed to generate signed URL for content image")
				}

				// แทนที่ path ภาพใน text
				textWithoutImages = strings.Replace(textWithoutImages, match[0], fmt.Sprintf("![Image](%s)", contentSignedUrl), 1)
			}

			contentTexts = append(contentTexts, textWithoutImages)
		}

		req := models.ArticleContentReq{
			ArticleName:  article.ArticleName,
			ArticleType:  article.ArticleType,
			ArticleImage: signedUrl,
			CreatedAt:    article.CreatedAt.Format(time.RFC3339),
			Contents:     contentTexts,
		}
		requests = append(requests, req)
	}

	return requests, nil
}

func (s *ArticleService) CountArticlesByType(articleType string) (int64, error) {
	count, err := s.isrcompanyRepo.CountArticlesByType(articleType)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *ArticleService) UploadSignedUrlArticleImage(fileName string, file io.Reader) (string, error) {
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: useSSL,
	})
	if err != nil {
		fmt.Println("MinIO client error:", err)
		return "", fmt.Errorf("failed to create MinIO client: %w", err)
	}

	uniqueFileName := fmt.Sprintf("%s_%s", uuid.New().String(), fileName)
	filePath := fmt.Sprintf("ISR/Article/%s", uniqueFileName)

	expires := time.Minute * 10
	presignedURL, err := minioClient.PresignedPutObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires)
	if err != nil {
		fmt.Println("Presigned URL error:", err)
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, file)
	if err != nil {
		fmt.Println("Failed to copy file data to buffer:", err)
		return "", fmt.Errorf("failed to copy file data to buffer: %w", err)
	}

	req, err := http.NewRequest("PUT", presignedURL.String(), buf)
	if err != nil {
		fmt.Println("HTTP request creation error:", err)
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("File upload error:", err)
		return "", fmt.Errorf("failed to upload file: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		fmt.Println("File upload failed, status:", res.Status, "body:", string(body))
		return "", fmt.Errorf("failed to upload file, status: %s", res.Status)
	}
	fmt.Println("File uploaded successfully, status:", res.Status)

	return filePath, nil
}

func (s *ArticleService) UpdateArticle(articleID string, updatedFields map[string]interface{}) error {
	return s.isrcompanyRepo.UpdateArticle(articleID, updatedFields)
}

func (s *ArticleService) DeleteOldImage(imageURL string) error {
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: useSSL,
	})
	if err != nil {
		return fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// ดึง bucket และ path ของรูปจาก URL
	bucketName := viper.GetString("aws.bucket_name")
	objectName := strings.TrimPrefix(imageURL, fmt.Sprintf("https://%s/%s/", viper.GetString("aws.endpoint"), bucketName))

	// ลบไฟล์เก่า
	err = minioClient.RemoveObject(context.Background(), bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete old image: %w", err)
	}
	return nil
}

func (s *ArticleService) GetArticleConfigNames() ([]string, error) {
	articleConfigNames := []string{"นำเสนอ", "ไลฟ์สไตล์", "เรื่องรถน่ารู้"}
	return articleConfigNames, nil
}

func (s *ArticleService) GetAllArticleAdmin() ([]models.ArticleReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetAllArticles()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.ArticleReq

	for _, domainRequest := range domainRequests {
		signedUrl, err := s.GenerateSignedUrl(domainRequest.ArticleImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for article image")
		}

		request := models.ArticleReq{
			ArticleID:    domainRequest.ArticleID,
			ArticleName:  domainRequest.ArticleName,
			ArticleType:  domainRequest.ArticleType,
			Status:       domainRequest.Status,
			ArticleImage: signedUrl,
			CreatedAt:    domainRequest.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}
