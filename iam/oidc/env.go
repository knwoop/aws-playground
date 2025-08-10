package main

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Environments struct {
	AWSRoleARN               string `envconfig:"AWS_ROLE_ARN" required:"true"`
	AWSRoleSessionName       string `envconfig:"AWS_ROLE_SESSION_NAME" default:"oidc-session"`
	AWSRegion                string `envconfig:"AWS_REGION" default:"us-east-1"`
	OIDCIssuer               string `envconfig:"OIDC_ISSUER" default:"https://oidc.example.com"`
	OIDCAudience             string `envconfig:"OIDC_AUDIENCE" default:"sts.amazonaws.com"`
	OIDCSubject              string `envconfig:"OIDC_SUBJECT" default:"service-account"`
	S3BucketName             string `envconfig:"S3_BUCKET_NAME"`
	OIDCTokenDurationSeconds int    `envconfig:"OIDC_TOKEN_DURATION_SECONDS" default:"3600"`
}

func LoadEnvironments() (*Environments, error) {
	var env Environments
	if err := envconfig.Process("", &env); err != nil {
		return nil, fmt.Errorf("failed to load environment variables: %w", err)
	}
	return &env, nil
}
