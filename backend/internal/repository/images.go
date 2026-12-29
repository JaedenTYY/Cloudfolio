package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
)

// ErrImageUsed protects references in both drafts and published snapshots.
var ErrImageUsed = errors.New("image_in_use")

// SaveImage stores only the sanitized representation.
func (s *Storage) SaveImage(ctx context.Context, user, id, mime string, data []byte) error {
	if s.fakeLogin {
		return errors.New("fake login cannot write images")
	}
	object := "images/" + user + "/" + id
	_, err := s.S3.PutObject(ctx, &s3.PutObjectInput{Bucket: &s.bucket, Key: &object, Body: bytes.NewReader(data), ContentType: &mime})
	if err != nil {
		return fmt.Errorf("upload image: %w", err)
	}
	row := ownerKey(user, "IMAGE#"+id)
	row["objectKey"] = str(object)
	row["contentType"] = str(mime)
	row["sizeBytes"] = number(int64(len(data)))
	ops := []write{
		{ConditionCheck: &types.ConditionCheck{TableName: &s.table, Key: ownerKey(user, "DELETING"), ConditionExpression: aws.String("attribute_not_exists(PK)")}},
		{Put: &types.Put{TableName: &s.table, Item: row, ConditionExpression: aws.String("attribute_not_exists(PK)")}},
	}
	err = s.transact(ctx, ops, []error{portfolio.ErrPending, portfolio.ErrConflict})
	if errors.Is(err, portfolio.ErrPending) {
		if _, cleanup := s.S3.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &object}); cleanup != nil {
			return fmt.Errorf("discard rejected upload: %w", cleanup)
		}
	}
	return err
}

// Snapshot resolves ownership and page content in the same consistent read.
func (s *Storage) Snapshot(ctx context.Context, slug string) (string, portfolio.Content, error) {
	var snap struct {
		Owner   string            `dynamodbav:"ownerId"`
		Content portfolio.Content `dynamodbav:"portfolio"`
	}
	err := s.lookup(ctx, key("SLUG#"+slug, "PUBLIC"), &snap)
	return snap.Owner, snap.Content, err
}

// OpenImage streams only objects with matching owner metadata.
func (s *Storage) OpenImage(ctx context.Context, user, id string) (io.ReadCloser, string, error) {
	var row struct {
		Key  string `dynamodbav:"objectKey"`
		MIME string `dynamodbav:"contentType"`
	}
	if err := s.lookup(ctx, ownerKey(user, "IMAGE#"+id), &row); err != nil {
		return nil, "", err
	}
	if row.Key != "images/"+user+"/"+id || (row.MIME != "image/jpeg" && row.MIME != "image/png") {
		return nil, "", portfolio.ErrMissing
	}
	out, err := s.S3.GetObject(ctx, &s3.GetObjectInput{Bucket: &s.bucket, Key: &row.Key})
	if err != nil {
		return nil, "", fmt.Errorf("read image: %w", err)
	}
	return out.Body, row.MIME, nil
}

// RemoveImage rejects concurrent reference changes before deleting the object.
func (s *Storage) RemoveImage(ctx context.Context, user, id string, v portfolio.Version) error {
	if s.fakeLogin {
		return errors.New("fake login cannot delete images")
	}
	condition := &types.ConditionCheck{TableName: &s.table, Key: ownerKey(user, "DRAFT"), ConditionExpression: aws.String("attribute_not_exists(PK)")}
	if v.ID != "" {
		condition.ConditionExpression = aws.String(matchVersion)
		condition.ExpressionAttributeValues = versionValues(v)
	}
	meta := ownerKey(user, "IMAGE#"+id)
	ops := []write{{ConditionCheck: condition}, {Update: &types.Update{TableName: &s.table, Key: meta, UpdateExpression: aws.String("SET removing = :yes"), ExpressionAttributeValues: item{":yes": &types.AttributeValueMemberBOOL{Value: true}}, ConditionExpression: aws.String("attribute_exists(PK)")}}}
	if err := s.transact(ctx, ops, []error{portfolio.ErrConflict, portfolio.ErrMissing}); err != nil {
		return err
	}
	object := "images/" + user + "/" + id
	if _, err := s.S3.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &object}); err != nil {
		return fmt.Errorf("delete image: %w", err)
	}
	_, err := s.DB.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: &s.table, Key: meta})
	return err
}
