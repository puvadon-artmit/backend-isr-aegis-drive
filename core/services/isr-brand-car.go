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

type Brand_CarService struct {
	isrbrandcarRepo ports.Brand_CarRepository
	minioClient     *minio.Client
}

func NewBrand_CarService(isrbrandcarRepo ports.Brand_CarRepository) servicesports.Brand_CarService {

	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	return &Brand_CarService{
		isrbrandcarRepo: isrbrandcarRepo,
		minioClient:     minioClient,
	}

}

func (s *Brand_CarService) GenerateSignedUrl(filePath string) (string, error) {

	expires := time.Hour * 99

	signedURL, err := s.minioClient.PresignedGetObject(context.Background(), viper.GetString("aws.bucket_name"), filePath, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL.String(), nil
}

func (s *Brand_CarService) GetAllBrand_Car() ([]models.Brand_CarReq, error) {
	domainRequests, err := s.isrbrandcarRepo.GetAll()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.Brand_CarReq

	for _, domainRequest := range domainRequests {
		// ใช้ค่า BrandImage จากฐานข้อมูลโดยตรง
		imageUrl, err := s.GenerateSignedUrl(domainRequest.BrandImage)
		if err != nil {
			logs.Error(err)
			return nil, fmt.Errorf("failed to generate signed URL for image: %w", err)
		}

		request := models.Brand_CarReq{
			BrandName:  domainRequest.BrandName,
			BrandImage: imageUrl,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *Brand_CarService) GetBrand_CarByType(typeCar string) ([]models.Brand_CarReq, error) {
	domainRequests, err := s.isrbrandcarRepo.GetByTypeCar(typeCar)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("failed to get cars by type: %w", err)
	}

	var requests []models.Brand_CarReq

	// สร้าง signed URL สำหรับแต่ละ BrandImage
	for _, domainRequest := range domainRequests {
		imageUrl, err := s.GenerateSignedUrl(domainRequest.BrandImage)
		if err != nil {
			logs.Error(err)
			return nil, fmt.Errorf("failed to generate signed URL for image: %w", err)
		}

		request := models.Brand_CarReq{
			BrandName:  domainRequest.BrandName,
			BrandImage: imageUrl,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *Brand_CarService) CreateBrand_Car(req models.Brand_CarResp) error {
	newID := uuid.New()

	domainISR := domains.Brand_Car{
		BrandID:    newID.String(),
		BrandName:  req.BrandName,
		TypeCar:    req.TypeCar,
		BrandImage: req.BrandImage,
	}

	err := s.isrbrandcarRepo.CreateBrand_Car(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance company: %w", err)
	}

	return nil
}

func (s *Brand_CarService) UploadSignedUrlBrand_CarImage(fileName string, file io.Reader) (string, error) {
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

	filePath := fmt.Sprintf("ISR/Brand_Car/2024/car/%s", fileName)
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
