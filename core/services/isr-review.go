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
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
)

type ReviewService struct {
	reviewRepo  ports.ReviewRepository
	minioClient *minio.Client
}

func NewReviewService(reviewRepo ports.ReviewRepository) servicesports.ReviewService {
	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	if reviewRepo == nil {
		log.Fatalf("plan insurance repository is not initialized")
	}

	return &ReviewService{
		reviewRepo:  reviewRepo,
		minioClient: minioClient,
	}
}

func (s *ReviewService) GenerateSignedUrl(filePath string) (string, error) {

	expires := time.Hour * 99

	signedURL, err := s.minioClient.PresignedGetObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL.String(), nil
}

func (s *ReviewService) GetAllReviewsSevice() ([]models.ReviewReq, error) {
	domainRequests, err := s.reviewRepo.GetAllReviews()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.ReviewReq

	for _, domainRequest := range domainRequests {
		if domainRequest.Status == "Disable" {
			continue
		}

		signedUrl, err := s.GenerateSignedUrl(domainRequest.Profile)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for Review image")
		}

		request := models.ReviewReq{
			ReviewText: domainRequest.ReviewText,
			Rating:     domainRequest.Rating,
			NameUser:   domainRequest.NameUser,
			Profile:    signedUrl,
			CreatedAt:  domainRequest.CreatedAt,
			Status:     domainRequest.Status,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *ReviewService) CreateReview(req models.ReviewResp) error {
	newID := uuid.New()

	domainISR := domains.Review{
		ReviewID:   newID.String(),
		Rating:     req.Rating,
		NameUser:   req.NameUser,
		ReviewText: req.ReviewText,
		Profile:    req.Profile,
		Status:     "Activate",
	}

	err := s.reviewRepo.CreateReview(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance company: %w", err)
	}

	return nil
}

func (s *ReviewService) UploadSignedUrlProfileImage(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("ISR/Review/%s", uniqueFileName)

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

func (s *ReviewService) GetAllReviewAdminSevice() ([]models.ReviewReqAdmin, error) {
	domainRequests, err := s.reviewRepo.GetAllReviews()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.ReviewReqAdmin

	for _, domainRequest := range domainRequests {

		signedUrl, err := s.GenerateSignedUrl(domainRequest.Profile)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for Review image")
		}

		request := models.ReviewReqAdmin{
			ReviewID:   domainRequest.ReviewID,
			ReviewText: domainRequest.ReviewText,
			Rating:     domainRequest.Rating,
			NameUser:   domainRequest.NameUser,
			Profile:    signedUrl,
			CreatedAt:  domainRequest.CreatedAt,
			Status:     domainRequest.Status,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *ReviewService) UpdateReview(ReviewID string, updatedFields map[string]interface{}) error {
	return s.reviewRepo.UpdateReviews(ReviewID, updatedFields)
}

func (s *ReviewService) DeleteOldImage(imageURL string) error {
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: useSSL,
	})
	if err != nil {
		return fmt.Errorf("failed to create MinIO client: %w", err)
	}

	bucketName := viper.GetString("aws.bucket_name")
	objectName := strings.TrimPrefix(imageURL, fmt.Sprintf("https://%s/%s/", viper.GetString("aws.endpoint"), bucketName))

	err = minioClient.RemoveObject(context.Background(), bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete old image: %w", err)
	}
	return nil
}

func (s *ReviewService) GetReviewByID(reviewID string) (*domains.Review, error) {
	Review, err := s.reviewRepo.GetReviewByID(reviewID)
	if err != nil {
		return nil, fmt.Errorf("failed to get Review: %w", err)
	}
	return Review, nil
}
