package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	var (
		listBucket = flag.Bool("list", false, "List bucket contents")
		showJWK    = flag.Bool("jwk", false, "Show public key in JWK format")
		showEnv    = flag.Bool("env", false, "Show environment configuration")
	)
	flag.Parse()

	env, err := LoadEnvironments()
	if err != nil {
		log.Fatalf("Failed to load environment: %v", err)
	}

	if *showEnv {
		fmt.Println("Environment Configuration:")
		fmt.Printf("AWS Role ARN: %s\n", env.AWSRoleARN)
		fmt.Printf("AWS Region: %s\n", env.AWSRegion)
		fmt.Printf("OIDC Issuer: %s\n", env.OIDCIssuer)
		fmt.Printf("OIDC Audience: %s\n", env.OIDCAudience)
		fmt.Printf("OIDC Subject: %s\n", env.OIDCSubject)
		fmt.Printf("S3 Bucket: %s\n", env.S3BucketName)
		return
	}

	tokenGenerator, err := NewOIDCTokenGenerator(env.OIDCIssuer, env.OIDCAudience)
	if err != nil {
		log.Fatalf("Failed to create token generator: %v", err)
	}

	if *showJWK {
		jwk, err := tokenGenerator.GetPublicKeyJWK()
		if err != nil {
			log.Fatalf("Failed to get JWK: %v", err)
		}
		jwkJSON, _ := json.MarshalIndent(jwk, "", "  ")
		fmt.Printf("Public Key JWK:\n%s\n", jwkJSON)
		fmt.Println("\nNote: This JWK should be registered with your OIDC provider.")
		return
	}

	ctx := context.Background()

	claims := map[string]interface{}{
		"email":          fmt.Sprintf("%s@example.com", env.OIDCSubject),
		"email_verified": true,
		"iat":            time.Now().Unix(),
		"exp":            time.Now().Add(time.Duration(env.OIDCTokenDurationSeconds) * time.Second).Unix(),
	}

	cfg, err := LoadAWSConfigWithOIDC(
		ctx,
		env.AWSRoleARN,
		env.AWSRoleSessionName,
		env.OIDCIssuer,
		env.OIDCAudience,
		env.OIDCSubject,
		claims,
	)
	if err != nil {
		log.Fatalf("Failed to load AWS config with OIDC: %v", err)
	}

	cfg.Region = env.AWSRegion

	if *listBucket {
		if env.S3BucketName == "" {
			log.Fatal("S3_BUCKET_NAME environment variable is required for listing bucket")
		}
		if err := listBucketContents(ctx, cfg, env.S3BucketName); err != nil {
			log.Fatalf("Failed to list bucket: %v", err)
		}
	} else {
		fmt.Println("Successfully authenticated with AWS using OIDC!")
		fmt.Printf("Role ARN: %s\n", env.AWSRoleARN)
		fmt.Printf("Session Name: %s\n", env.AWSRoleSessionName)
		fmt.Printf("Region: %s\n", env.AWSRegion)
	}
}

func listBucketContents(ctx context.Context, cfg aws.Config, bucketName string) error {
	client := s3.NewFromConfig(cfg)

	fmt.Printf("Listing contents of bucket: %s\n\n", bucketName)

	paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucketName),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("failed to list objects: %w", err)
		}

		for _, obj := range page.Contents {
			fmt.Printf("- %s (Size: %d bytes, Modified: %s)\n",
				*obj.Key, obj.Size, obj.LastModified.Format("2006-01-02 15:04:05"))
		}
	}

	return nil
}
