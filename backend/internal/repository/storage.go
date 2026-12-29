package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jaedentyy/cloudfolio/backend/internal/config"
)

// Storage holds the shared SDK clients for domain repositories.
type Storage struct {
	DB        *dynamodb.Client
	S3        *s3.Client
	table     string
	bucket    string
	fakeLogin bool
	local     bool
}

// NewStorage loads SDK defaults without probing either storage service.
func NewStorage(ctx context.Context, cfg config.Config) (*Storage, error) {
	sdk, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(cfg.AWSRegion),
		awsconfig.WithHTTPClient(&http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}))
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}
	local := cfg.DynamoDBEndpoint != ""
	db := dynamodb.NewFromConfig(sdk, func(o *dynamodb.Options) {
		if local {
			o.BaseEndpoint = aws.String(cfg.DynamoDBEndpoint)
			// DynamoDB Local requires signed requests. Never send lab credentials to the emulator.
			o.Credentials = credentials.NewStaticCredentialsProvider(rand.Text(), rand.Text(), "")
		}
	})
	return &Storage{DB: db, S3: s3.NewFromConfig(sdk), table: cfg.DynamoDBTableName, bucket: cfg.S3BucketName, fakeLogin: cfg.FakeLogin, local: local}, nil
}

// InitLocalTable creates the development table without replacing existing data.
func (s *Storage) InitLocalTable(ctx context.Context) error {
	if !s.local {
		return errors.New("local setup requires DYNAMODB_ENDPOINT")
	}
	name := aws.String(s.table)
	pk, sk := aws.String("PK"), aws.String("SK")
	_, err := s.DB.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: name, BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: pk, AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: sk, AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: pk, KeyType: types.KeyTypeHash},
			{AttributeName: sk, KeyType: types.KeyTypeRange},
		},
	})
	var exists *types.ResourceInUseException
	if err != nil && !errors.As(err, &exists) {
		return fmt.Errorf("create local table: %w", err)
	}
	out, err := s.DB.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: name})
	if err != nil {
		return fmt.Errorf("describe local table: %w", err)
	}
	t := out.Table
	if t == nil || len(t.KeySchema) != 2 ||
		aws.ToString(t.KeySchema[0].AttributeName) != "PK" || t.KeySchema[0].KeyType != types.KeyTypeHash ||
		aws.ToString(t.KeySchema[1].AttributeName) != "SK" || t.KeySchema[1].KeyType != types.KeyTypeRange {
		return errors.New("expected PK partition key and SK sort key")
	}
	for _, a := range t.AttributeDefinitions {
		if (aws.ToString(a.AttributeName) == "PK" || aws.ToString(a.AttributeName) == "SK") && a.AttributeType != types.ScalarAttributeTypeS {
			return errors.New("expected string PK and SK")
		}
	}
	return nil
}
