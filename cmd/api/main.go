package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	accessKey := os.Getenv("MINIO_ROOT_USER")
	secretKey := os.Getenv("MINIO_ROOT_PASSWORD")
	endpoint := os.Getenv("MINIO_ROOT_HOST")
	useSSL := false

	var err error

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	bucket := "testbucket"
	object := "uploads/photo.jpg"

	expiry := 15 * time.Minute
	url, err := minioClient.PresignedPutObject(ctx, bucket, object, expiry)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Upload url: ")
	fmt.Println(url.String())
}
