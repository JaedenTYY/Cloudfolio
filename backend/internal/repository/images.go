package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
)

// ErrImageUsed protects references in both drafts and published snapshots.
var ErrImageUsed = errors.New("image_in_use")

// ImageInfo includes the upload time so abandoned reservations can be reclaimed.
type ImageInfo struct {
	ID       string `dynamodbav:"SK"`
	Created  int64  `dynamodbav:"createdAt"`
	Removing bool   `dynamodbav:"removing"`
}

// Inventory reads the upload generation first. A racing upload invalidates
// this count at reservation time. Concurrent removals can only free space.
func (s *Storage) Inventory(ctx context.Context, user string) ([]ImageInfo, string, error) {
	var state struct {
		Last string `dynamodbav:"lastUpload"`
	}
	if err := s.lookup(ctx, ownerKey(user, "UPLOADS"), &state); err != nil && !errors.Is(err, portfolio.ErrMissing) {
		return nil, "", err
	}
	pages := dynamodb.NewQueryPaginator(s.DB, &dynamodb.QueryInput{
		TableName: &s.table, ConsistentRead: aws.Bool(true),
		KeyConditionExpression:    aws.String("PK = :pk AND begins_with(SK, :prefix)"),
		ProjectionExpression:      aws.String("SK, createdAt, removing"),
		ExpressionAttributeValues: item{":pk": str("USER#" + user), ":prefix": str("IMAGE#")},
	})
	var images []ImageInfo
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, "", fmt.Errorf("list uploads: %w", err)
		}
		for _, row := range page.Items {
			var info ImageInfo
			if err = attributevalue.UnmarshalMap(row, &info); err != nil {
				return nil, "", err
			}
			info.ID = strings.TrimPrefix(info.ID, "IMAGE#")
			images = append(images, info)
		}
	}
	return images, state.Last, nil
}

// SaveImage reserves metadata before writing S3. Only a completed upload
// may be referenced. A failed or ambiguous write stays discoverable for cleanup.
func (s *Storage) SaveImage(ctx context.Context, user, id, mime string, data []byte, last string) error {
	if s.fakeLogin {
		return errors.New("fake login cannot write images")
	}
	object := "images/" + user + "/" + id
	row := ownerKey(user, "IMAGE#"+id)
	row["objectKey"] = str(object)
	row["contentType"] = str(mime)
	row["sizeBytes"] = number(int64(len(data)))
	row["createdAt"] = number(time.Now().Unix())
	row["uploading"] = &types.AttributeValueMemberBOOL{Value: true}
	state := ownerKey(user, "UPLOADS")
	state["lastUpload"] = str(id)
	generation := &types.Put{TableName: &s.table, Item: state, ConditionExpression: aws.String("attribute_not_exists(PK)")}
	if last != "" {
		generation.ConditionExpression = aws.String("lastUpload = :last")
		generation.ExpressionAttributeValues = item{":last": str(last)}
	}
	guard := write{ConditionCheck: &types.ConditionCheck{TableName: &s.table, Key: ownerKey(user, "DELETING"), ConditionExpression: aws.String("attribute_not_exists(PK)")}}
	ops := []write{guard, {Put: generation}, {Put: &types.Put{TableName: &s.table, Item: row, ConditionExpression: aws.String("attribute_not_exists(PK)")}}}
	if err := s.transact(ctx, ops, []error{portfolio.ErrPending, portfolio.ErrConflict, portfolio.ErrConflict}); err != nil {
		return err
	}
	if _, err := s.S3.PutObject(ctx, &s3.PutObjectInput{Bucket: &s.bucket, Key: &object, Body: bytes.NewReader(data), ContentType: &mime}); err != nil {
		return fmt.Errorf("upload image: %w", err)
	}
	finish := write{Update: &types.Update{
		TableName: &s.table, Key: ownerKey(user, "IMAGE#"+id),
		UpdateExpression:    aws.String("REMOVE uploading"),
		ConditionExpression: aws.String("attribute_exists(uploading) AND attribute_not_exists(removing)"),
	}}
	return s.transact(ctx, []write{guard, finish}, []error{portfolio.ErrPending, portfolio.ErrConflict})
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
		Key       string `dynamodbav:"objectKey"`
		MIME      string `dynamodbav:"contentType"`
		Uploading bool   `dynamodbav:"uploading"`
		Removing  bool   `dynamodbav:"removing"`
	}
	if err := s.lookup(ctx, ownerKey(user, "IMAGE#"+id), &row); err != nil {
		return nil, "", err
	}
	if row.Uploading || row.Removing || row.Key != "images/"+user+"/"+id || (row.MIME != "image/jpeg" && row.MIME != "image/png") {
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
	ops := []write{{ConditionCheck: condition}, {Update: &types.Update{
		TableName: &s.table, Key: meta, UpdateExpression: aws.String("SET removing = :yes"),
		ExpressionAttributeValues: item{":yes": &types.AttributeValueMemberBOOL{Value: true}, ":cutoff": number(time.Now().Add(-time.Minute).Unix())},
		ConditionExpression:       aws.String("attribute_exists(PK) AND (attribute_not_exists(uploading) OR createdAt < :cutoff)"),
	}}}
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
