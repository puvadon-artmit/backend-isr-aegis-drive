package aws

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"io"
	"net/http"

	"github.com/disintegration/imaging"
)

func GetPhotoBase64ImageFromSignedURL(key string) (string, error) {
	if !fileExistsInS3(key) {
		return "", nil
	}
	signedURL, err := getSignedUrlFunction(key)
	if err != nil {
		fmt.Printf("Failed to get signed URL for key %s: %v\n", key, err)
		return "", fmt.Errorf("failed to get signed URL: %w", err)
	}

	fmt.Printf("Successfully obtained signed URL for key %s\n", key)

	base64Str, err := ConvertImageURLToBase64(signedURL)
	if err != nil {
		fmt.Printf("Failed to get Base64 image for key %s: %v\n", key, err)
		return "", fmt.Errorf("failed to get Base64 image: %w", err)
	}

	return base64Str, nil
}

func ConvertImageURLToBase64(signedUrl string) (string, error) {
	resp, err := http.Get(signedUrl)
	if err != nil {
		return "", fmt.Errorf("getBase64Image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("getBase64Image: failed to fetch image, status code %d", resp.StatusCode)
	}

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("getBase64Image: %w", err)
	}

	fmt.Printf("Downloaded image size: %d bytes\n", len(buf))

	_, format, err := image.DecodeConfig(bytes.NewReader(buf))
	if err != nil {
		return "", fmt.Errorf("getBase64Image: %w", err)
	}

	fmt.Printf("Image format: %s\n", format)

	var img image.Image
	switch format {
	case "jpeg":
		img, _, err = image.Decode(bytes.NewReader(buf))
		if err != nil {
			return "", fmt.Errorf("getBase64Image: failed to decode JPEG: %w", err)
		}
	case "png":
		img, _, err = image.Decode(bytes.NewReader(buf))
		if err != nil {
			return "", fmt.Errorf("getBase64Image: failed to decode PNG: %w", err)
		}
	case "gif":
		img, _, err = image.Decode(bytes.NewReader(buf))
		if err != nil {
			return "", fmt.Errorf("getBase64Image: failed to decode GIF: %w", err)
		}
	default:
		return "", fmt.Errorf("getBase64Image: unsupported image format %s", format)
	}

	encodedBuf := new(bytes.Buffer)
	if err := imaging.Encode(encodedBuf, img, imaging.PNG); err != nil {
		return "", fmt.Errorf("getBase64Image: failed to encode image to PNG: %w", err)
	}

	base64Str := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encodedBuf.Bytes())

	return base64Str, nil
}
