package main

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/aws/aws-sdk-go-v2/service/sts/types"
)

type WebIdentityRoleProvider struct {
	stsClient       *sts.Client
	roleArn         string
	roleSessionName string
	tokenGenerator  *OIDCTokenGenerator
	duration        time.Duration
}

func NewWebIdentityRoleProvider(roleArn, roleSessionName string, tokenGenerator *OIDCTokenGenerator) (*WebIdentityRoleProvider, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(aws.AnonymousCredentials{}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	return &WebIdentityRoleProvider{
		stsClient:       sts.NewFromConfig(cfg),
		roleArn:         roleArn,
		roleSessionName: roleSessionName,
		tokenGenerator:  tokenGenerator,
		duration:        time.Hour,
	}, nil
}

func (p *WebIdentityRoleProvider) AssumeRoleWithWebIdentity(ctx context.Context, subject string, claims map[string]any) (*types.Credentials, error) {
	token, err := p.tokenGenerator.GenerateToken(subject, claims)
	if err != nil {
		return nil, fmt.Errorf("failed to generate OIDC token: %w", err)
	}

	input := &sts.AssumeRoleWithWebIdentityInput{
		RoleArn:          aws.String(p.roleArn),
		RoleSessionName:  aws.String(p.roleSessionName),
		WebIdentityToken: aws.String(token),
		DurationSeconds:  aws.Int32(int32(p.duration.Seconds())),
	}

	result, err := p.stsClient.AssumeRoleWithWebIdentity(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to assume role with web identity: %w", err)
	}

	return result.Credentials, nil
}

type OIDCCredentialsProvider struct {
	provider     *WebIdentityRoleProvider
	subject      string
	claims       map[string]any
	expiryWindow time.Duration
	credentials  *types.Credentials
}

func NewOIDCCredentialsProvider(provider *WebIdentityRoleProvider, subject string, claims map[string]any) *OIDCCredentialsProvider {
	return &OIDCCredentialsProvider{
		provider:     provider,
		subject:      subject,
		claims:       claims,
		expiryWindow: 5 * time.Minute,
	}
}

func (p *OIDCCredentialsProvider) Retrieve(ctx context.Context) (aws.Credentials, error) {
	if p.credentials == nil || p.isExpired() {
		creds, err := p.provider.AssumeRoleWithWebIdentity(ctx, p.subject, p.claims)
		if err != nil {
			return aws.Credentials{}, err
		}
		p.credentials = creds
	}

	return aws.Credentials{
		AccessKeyID:     aws.ToString(p.credentials.AccessKeyId),
		SecretAccessKey: aws.ToString(p.credentials.SecretAccessKey),
		SessionToken:    aws.ToString(p.credentials.SessionToken),
		Source:          "OIDCWebIdentity",
		CanExpire:       true,
		Expires:         aws.ToTime(p.credentials.Expiration),
	}, nil
}

func (p *OIDCCredentialsProvider) isExpired() bool {
	if p.credentials == nil || p.credentials.Expiration == nil {
		return true
	}

	return time.Until(*p.credentials.Expiration) < p.expiryWindow
}

func LoadAWSConfigWithOIDC(ctx context.Context, roleArn, roleSessionName, issuer, audience, subject string, claims map[string]any) (aws.Config, error) {
	tokenGenerator, err := NewOIDCTokenGenerator(issuer, audience)
	if err != nil {
		return aws.Config{}, fmt.Errorf("failed to create token generator: %w", err)
	}

	webIdentityProvider, err := NewWebIdentityRoleProvider(roleArn, roleSessionName, tokenGenerator)
	if err != nil {
		return aws.Config{}, fmt.Errorf("failed to create web identity provider: %w", err)
	}

	credProvider := NewOIDCCredentialsProvider(webIdentityProvider, subject, claims)

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("", "", "")),
	)
	if err != nil {
		return aws.Config{}, fmt.Errorf("failed to load default config: %w", err)
	}

	cfg.Credentials = credProvider

	return cfg, nil
}
