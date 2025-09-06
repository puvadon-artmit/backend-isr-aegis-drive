package aws

import (
	"context"
	"encoding/base64"
	"fmt"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
)

var minioClient *minio.Client

func GetDataS3(key, name, dir string) error {
	if !fileExistsInS3(key) {
		fmt.Printf("File %s does not exist in S3 bucket %s\n", key, viper.GetString("aws.bucket_name"))
		return nil
	}

	fileType := "pdf"
	file, err := GetBase64ImageFromSignedURL(key, fileType)
	if err != nil {
		return fmt.Errorf("getDataS3: failed to get base64 image: %w", err)
	}

	base64Data := file
	if idx := strings.Index(file, "base64,"); idx != -1 {
		base64Data = file[idx+7:]
	}

	buf, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return fmt.Errorf("getDataS3: failed to decode base64 data: %w", err)
	}

	if err := downloadFileToDisk(buf, name, dir); err != nil {
		return fmt.Errorf("getDataS3: failed to download file to disk: %w", err)
	}

	return nil
}

func initMinioClient() error {
	var err error
	minioClient, err = minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	return err
}

func fileExistsInS3(key string) bool {
	if minioClient == nil {
		if err := initMinioClient(); err != nil {
			fmt.Printf("unable to initialize MinIO client: %v\n", err)
			return false
		}
	}

	if viper.GetString("aws.accesskeyid") == "" || viper.GetString("aws.secret") == "" {
		fmt.Println("missing AWS credentials")
		return false
	}

	_, err := minioClient.StatObject(context.Background(), viper.GetString("aws.bucket_name"), key, minio.StatObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return false
		}
		fmt.Printf("fileExistsInS3: %v\n", err)
		return false
	}

	return true
}

func GetBase64ImageFromSignedURL(key, fileType string) (string, error) {
	signedUrl, err := getSignedUrlFunction(key)
	if err != nil {
		return "", fmt.Errorf("getBase64ImageFromSignedUrl: %w", err)
	}

	base64, err := getBase64PDF(signedUrl, fileType)
	if err != nil {
		return "", fmt.Errorf("getBase64ImageFromSignedUrl: %w", err)
	}

	return base64, nil
}

func getSignedUrlFunction(key string) (string, error) {
	if viper.GetString("aws.accesskeyid") == "" || viper.GetString("aws.secret") == "" {
		return "", fmt.Errorf("missing AWS credentials")
	}

	minioClient, err := minio.New(viper.GetString("aws.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("aws.accesskeyid"), viper.GetString("aws.secret"), ""),
		Secure: true,
	})
	if err != nil {
		return "", fmt.Errorf("unable to create MinIO client: %w", err)
	}

	expiry := time.Minute * 10

	presignedURL, err := minioClient.PresignedGetObject(context.Background(), viper.GetString("aws.bucket_name"), key, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("getSignedUrlFunction: %w", err)
	}

	return presignedURL.String(), nil
}

func getBase64PDF(signedUrl, fileType string) (string, error) {
	resp, err := http.Get(signedUrl)
	if err != nil {
		return "", fmt.Errorf("getBase64PDF: %w", err)
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("getBase64PDF: %w", err)
	}

	if fileType != "pdf" {
		return "", fmt.Errorf("getBase64PDF: unsupported file type %s", fileType)
	}

	base64Str := "data:application/pdf;base64," + base64.StdEncoding.EncodeToString(buf)

	return base64Str, nil
}

func downloadFileToDisk(data []byte, name, dir string) error {
	fileExtension := "pdf"

	filePath := fmt.Sprintf("%s/%s.%s", dir, name, fileExtension)
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("downloadFileToDisk: %w", err)
	}
	defer file.Close()

	_, err = file.Write(data)
	if err != nil {
		return fmt.Errorf("downloadFileToDisk: %w", err)
	}

	return nil
}
