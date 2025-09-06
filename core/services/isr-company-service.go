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
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
)

type insuranceCompanyService struct {
	isrcompanyRepo ports.InsuranceCompanyRepository
	minioClient    *minio.Client
}

func NewInsuranceCompanyService(isrcompanyRepo ports.InsuranceCompanyRepository) servicesports.InsuranceCompanyService {
	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	return &insuranceCompanyService{
		isrcompanyRepo: isrcompanyRepo,
		minioClient:    minioClient,
	}
}

func (s *insuranceCompanyService) GenerateSignedUrl(filePath string) (string, error) {

	expires := time.Hour * 99

	signedURL, err := s.minioClient.PresignedGetObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL.String(), nil
}

func (s *insuranceCompanyService) GetAllInsuranceCompanies() ([]models.InsuranceCompanyReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetAll()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.InsuranceCompanyReq

	for _, domainRequest := range domainRequests {
		imageUrl, err := s.GenerateSignedUrl(domainRequest.InsuranceCompanyImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for insurance company image")
		}

		request := models.InsuranceCompanyReq{
			InsuranceCompanyName:  domainRequest.InsuranceCompanyName,
			InsuranceCompanyImage: imageUrl,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *insuranceCompanyService) CreateInsuranceCompany(req models.InsuranceCompanyResp) error {
	newID := uuid.New()

	domainISR := domains.InsuranceCompany{
		InsuranceCompanyID:    newID.String(),
		InsuranceCompanyName:  req.InsuranceCompanyName,
		InsuranceCompanyImage: req.InsuranceCompanyImage,
	}

	err := s.isrcompanyRepo.CreateInsuranceCompany(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance company: %w", err)
	}

	return nil
}

func (s *insuranceCompanyService) UploadSignedUrlInsuranceCompanyImage(fileName string, file io.Reader) (string, error) {
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: useSSL,
	})
	if err != nil {
		fmt.Println("MinIO client error:", err)
		return "", fmt.Errorf("failed to create MinIO client: %w", err)
	}
	fmt.Println("MinIO client created successfully")

	filePath := fmt.Sprintf("ISR/InsuranceCompany/%s", fileName)
	fmt.Println("File path:", filePath)

	expires := time.Minute * 10
	presignedURL, err := minioClient.PresignedPutObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires)
	if err != nil {
		fmt.Println("Presigned URL error:", err)
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	fmt.Println("Presigned URL generated:", presignedURL)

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

func (s *insuranceCompanyService) GetAllInsuranceCompanieAdmin() ([]models.InsuranceCompanyAdminReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetAll()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.InsuranceCompanyAdminReq

	for _, domainRequest := range domainRequests {
		imageUrl, err := s.GenerateSignedUrl(domainRequest.InsuranceCompanyImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for insurance company image")
		}

		request := models.InsuranceCompanyAdminReq{
			InsuranceCompanyID:    domainRequest.InsuranceCompanyID,
			InsuranceCompanyName:  domainRequest.InsuranceCompanyName,
			InsuranceCompanyImage: imageUrl,
		}
		requests = append(requests, request)
	}

	return requests, nil
}
