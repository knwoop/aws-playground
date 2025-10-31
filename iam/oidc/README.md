# AWS OIDC Provider Implementation

This implementation provides OIDC (OpenID Connect) authentication for AWS, similar to Google Cloud's Workload Identity Federation.

## Overview

The implementation allows you to:
- Generate OIDC tokens locally
- Exchange OIDC tokens for AWS credentials using AssumeRoleWithWebIdentity
- Use the obtained credentials to access AWS services (e.g., S3)

## Setup

### 1. Environment Variables

Copy `.envrc.sample` to `.envrc` and configure:

```bash
cp .envrc.sample .envrc
# Edit .envrc with your configuration
source .envrc
```

Required environment variables:
- `AWS_ROLE_ARN`: The ARN of the IAM role to assume
- `AWS_ROLE_SESSION_NAME`: Session name for the assumed role (default: "oidc-session")
- `AWS_REGION`: AWS region (default: "us-east-1")
- `OIDC_ISSUER`: Your OIDC provider URL (default: "https://oidc.example.com")
- `OIDC_AUDIENCE`: Audience for the OIDC token (default: "sts.amazonaws.com")
- `OIDC_SUBJECT`: Subject claim for the token (default: "service-account")
- `S3_BUCKET_NAME`: S3 bucket name for testing

### 2. AWS IAM Role Configuration

Create an IAM role with a trust policy that allows AssumeRoleWithWebIdentity:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Federated": "arn:aws:iam::123456789012:oidc-provider/your-oidc-provider.com"
      },
      "Action": "sts:AssumeRoleWithWebIdentity",
      "Condition": {
        "StringEquals": {
          "your-oidc-provider.com:aud": "sts.amazonaws.com",
          "your-oidc-provider.com:sub": "service-account"
        }
      }
    }
  ]
}
```

### 3. Install Dependencies

```bash
go mod download
```

## Usage

### Show JWK Public Key

Generate and display the public key in JWK format (needed for OIDC provider configuration):

```bash
go run . -jwk
```

### Show Environment Configuration

Display current environment configuration:

```bash
go run . -env
```

### Test Authentication

Test OIDC authentication without performing any operations:

```bash
go run .
```

### List S3 Bucket Contents

List contents of the configured S3 bucket:

```bash
go run . -list
```

## Architecture

The implementation consists of:

1. **Token Generator** (`token.go`): Generates JWT tokens with RS256 signing
2. **STS Integration** (`sts.go`): Handles AssumeRoleWithWebIdentity flow
3. **Environment Config** (`env.go`): Manages environment-based configuration
4. **Main Application** (`main.go`): CLI interface and S3 operations

## Security Notes

- The implementation generates RSA keys dynamically for demonstration
- In production, use proper key management and register public keys with your OIDC provider
- Ensure IAM roles have appropriate trust policies and permissions
- Never commit credentials or sensitive configuration to version control