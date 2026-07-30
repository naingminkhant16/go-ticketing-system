package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	apperror "ticketing-system/common/error"
	"ticketing-system/config/cloud"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3 struct {
	client *s3.Client
}

func NewS3(client *s3.Client) *S3 {
	return &S3{client: client}
}

func (s S3) Upload(ctx context.Context, key string, body io.Reader) (string, error) {
	if s.client == nil {
		log.Println(s.client)
		log.Println("S3 client is unavailable")
		return "", apperror.InternalServer("s3 service is unavailable")
	}

	log.Printf("Uploading %s to S3", key)
	_, err := s.client.PutObject(
		ctx,
		&s3.PutObjectInput{Bucket: aws.String(cloud.S3Bucket), Key: aws.String(key), Body: body},
	)
	if err != nil {
		log.Println("failed to upload to S3 bucket!", err)
		return "", err
	}
	return key, nil
}

func (s S3) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(cloud.S3Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Println("failed to delete from S3 bucket!", err)
	}
	return err
}

func (s S3) GetPresignedURL(ctx context.Context, key string, lifetime time.Duration) (string, error) {
	presignClient := s3.NewPresignClient(s.client)

	presignedReq, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(cloud.S3Bucket),
		Key:    aws.String(key),
	}, func(options *s3.PresignOptions) {
		options.Expires = lifetime
	})

	if err != nil {
		log.Printf("Couldn't get presigned URL for %s/%s: %v\n", cloud.S3Bucket, key, err)
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return presignedReq.URL, err
}
