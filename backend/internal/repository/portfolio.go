package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
)

type item = map[string]types.AttributeValue
type write = types.TransactWriteItem

func str(v string) types.AttributeValue { return &types.AttributeValueMemberS{Value: v} }
func number(n int64) types.AttributeValue {
	return &types.AttributeValueMemberN{Value: strconv.FormatInt(n, 10)}
}
func key(pk, sk string) item        { return item{"PK": str(pk), "SK": str(sk)} }
func ownerKey(user, sk string) item { return key("USER#"+user, sk) }
func versionValues(v portfolio.Version) item {
	return item{":id": str(v.ID), ":rev": number(v.Revision)}
}

const matchVersion = "draftId = :id AND revision = :rev"

func (s *Storage) read(ctx context.Context, k item, d *portfolio.Draft) error {
	out, err := s.DB.GetItem(ctx, &dynamodb.GetItemInput{TableName: &s.table, Key: k, ConsistentRead: aws.Bool(true)})
	if err != nil {
		return fmt.Errorf("read portfolio: %w", err)
	}
	if out.Item == nil {
		return portfolio.ErrMissing
	}
	err = attributevalue.UnmarshalMapWithOptions(out.Item, d, func(o *attributevalue.DecoderOptions) { o.TagKey = "json" })
	if err != nil {
		return fmt.Errorf("decode portfolio: %w", err)
	}
	return nil
}

// Draft returns the draft or the version pending cleanup.
func (s *Storage) Draft(ctx context.Context, user string) (portfolio.Draft, error) {
	var d portfolio.Draft
	err := s.read(ctx, ownerKey(user, "DRAFT"), &d)
	if errors.Is(err, portfolio.ErrMissing) {
		err = s.read(ctx, ownerKey(user, "DELETING"), &d)
		if err == nil {
			err = portfolio.ErrPending
		}
	}
	return d, err
}

// Public returns only the snapshot associated with a slug.
func (s *Storage) Public(ctx context.Context, slug string) (portfolio.Content, error) {
	var d portfolio.Draft
	err := s.read(ctx, key("SLUG#"+slug, "PUBLIC"), &d)
	return d.Portfolio, err
}

func (s *Storage) transact(ctx context.Context, ops []write, failures []error) error {
	// Retry only an explicitly cancelled transaction, with the original conditions.
	for attempt := 0; ; attempt++ {
		_, err := s.DB.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: ops})
		if err == nil {
			return nil
		}
		var canceled *types.TransactionCanceledException
		conflict := false
		if errors.As(err, &canceled) {
			for i, r := range canceled.CancellationReasons {
				switch aws.ToString(r.Code) {
				case "None", "":
				case "ConditionalCheckFailed":
					if i < len(failures) {
						return failures[i]
					}
				case "TransactionConflict":
					conflict = true
				default:
					return fmt.Errorf("portfolio transaction: %w", err)
				}
			}
		}
		if !conflict {
			return fmt.Errorf("portfolio transaction: %w", err)
		}
		if attempt > 0 {
			return portfolio.ErrConflict
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func (s *Storage) removeSlug(user, slug string) write {
	return write{Delete: &types.Delete{TableName: &s.table, Key: key("SLUG#"+slug, "PUBLIC"), ConditionExpression: aws.String("attribute_not_exists(PK) OR ownerId = :owner"), ExpressionAttributeValues: item{":owner": str(user)}}}
}

// Save conditionally replaces a draft without modifying its public copy.
func (s *Storage) Save(ctx context.Context, user string, d portfolio.Draft, ids []string) error {
	return s.writeDraft(ctx, user, d, nil, false, ids)
}

// Publish commits the draft revision and slug changes together.
func (s *Storage) Publish(ctx context.Context, user string, d portfolio.Draft, old *string, ids []string) error {
	return s.writeDraft(ctx, user, d, old, true, ids)
}

func (s *Storage) writeDraft(ctx context.Context, user string, d portfolio.Draft, old *string, publish bool, ids []string) error {
	data, err := attributevalue.MarshalMapWithOptions(d, func(o *attributevalue.EncoderOptions) { o.TagKey = "json" })
	if err != nil {
		return fmt.Errorf("encode draft: %w", err)
	}
	data["PK"] = str("USER#" + user)
	data["SK"] = str("DRAFT")
	data["updatedAt"] = number(time.Now().Unix())
	put := &types.Put{TableName: &s.table, Item: data, ConditionExpression: aws.String("attribute_not_exists(PK)")}
	ops := []write{{Put: put}}
	failures := []error{portfolio.ErrConflict}
	if d.Revision == 1 {
		ops = append(ops, write{ConditionCheck: &types.ConditionCheck{TableName: &s.table, Key: ownerKey(user, "DELETING"), ConditionExpression: aws.String("attribute_not_exists(PK)")}})
		failures = append(failures, portfolio.ErrPending)
	} else {
		put.ConditionExpression = aws.String(matchVersion)
		put.ExpressionAttributeValues = versionValues(portfolio.Version{ID: d.ID, Revision: d.Revision - 1})
	}
	if publish && d.PublishedSlug != nil {
		snapshot := key("SLUG#"+*d.PublishedSlug, "PUBLIC")
		snapshot["ownerId"] = str(user)
		snapshot["publishedAt"] = data["updatedAt"]
		snapshot["revision"] = number(d.Revision)
		snapshot["portfolio"] = data["portfolio"]
		ops = append(ops, write{Put: &types.Put{TableName: &s.table, Item: snapshot, ConditionExpression: aws.String("attribute_not_exists(PK) OR ownerId = :owner"), ExpressionAttributeValues: item{":owner": str(user)}}})
		failures = append(failures, portfolio.ErrSlug)
	}
	if old != nil && (d.PublishedSlug == nil || *old != *d.PublishedSlug) {
		ops = append(ops, s.removeSlug(user, *old))
		failures = append(failures, portfolio.ErrConflict)
	}
	for _, id := range ids {
		ops = append(ops, write{ConditionCheck: &types.ConditionCheck{TableName: &s.table, Key: ownerKey(user, "IMAGE#"+id), ConditionExpression: aws.String("attribute_exists(PK) AND attribute_not_exists(removing) AND attribute_not_exists(uploading)")}})
		failures = append(failures, portfolio.ErrInvalid)
	}
	return s.transact(ctx, ops, failures)
}

// BeginDelete atomically replaces the draft and public entry with a cleanup marker.
func (s *Storage) BeginDelete(ctx context.Context, user string, d portfolio.Draft) error {
	marker := ownerKey(user, "DELETING")
	marker["draftId"] = str(d.ID)
	marker["revision"] = number(d.Revision)
	ops := []write{
		{Delete: &types.Delete{TableName: &s.table, Key: ownerKey(user, "DRAFT"), ConditionExpression: aws.String(matchVersion), ExpressionAttributeValues: versionValues(d.Version)}},
		{Put: &types.Put{TableName: &s.table, Item: marker, ConditionExpression: aws.String("attribute_not_exists(PK)")}},
	}
	failures := []error{portfolio.ErrStale, portfolio.ErrStale}
	if d.PublishedSlug != nil {
		ops = append(ops, s.removeSlug(user, *d.PublishedSlug))
		failures = append(failures, portfolio.ErrStale)
	}
	return s.transact(ctx, ops, failures)
}

// DeleteAllImages drains the first page repeatedly because each success removes its metadata.
func (s *Storage) DeleteAllImages(ctx context.Context, user string, v portfolio.Version) error {
	marker := ownerKey(user, "DELETING")
	for {
		page, err := s.DB.Query(ctx, &dynamodb.QueryInput{TableName: &s.table, ConsistentRead: aws.Bool(true), KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :prefix)"), ExpressionAttributeValues: item{":pk": str("USER#" + user), ":prefix": str("IMAGE#")}})
		if err != nil {
			return fmt.Errorf("list owner images: %w", err)
		}
		if len(page.Items) == 0 {
			break
		}
		if s.fakeLogin {
			return errors.New("fake login cannot delete S3 objects")
		}
		// A delayed retry must never touch a replacement draft's images.
		var current portfolio.Draft
		if err = s.read(ctx, marker, &current); err != nil {
			return err
		}
		if current.Version != v {
			return portfolio.ErrStale
		}
		for _, row := range page.Items {
			// Let an in-flight PutObject finish before deleting its key.
			if _, pending := row["uploading"]; pending {
				if created, ok := row["createdAt"].(*types.AttributeValueMemberN); ok {
					ts, err := strconv.ParseInt(created.Value, 10, 64)
					if err != nil || time.Since(time.Unix(ts, 0)) < time.Minute {
						return portfolio.ErrCleanup
					}
				}
			}
			sk, ok := row["SK"].(*types.AttributeValueMemberS)
			if !ok || len(sk.Value) <= len("IMAGE#") {
				return portfolio.ErrInvalid
			}
			object := "images/" + user + "/" + sk.Value[len("IMAGE#"):]
			stored, ok := row["objectKey"].(*types.AttributeValueMemberS)
			if !ok || stored.Value != object {
				return portfolio.ErrInvalid
			}
			if _, err = s.S3.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &s.bucket, Key: &object}); err != nil {
				return fmt.Errorf("delete image: %w", err)
			}
			if _, err = s.DB.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: &s.table, Key: ownerKey(user, sk.Value)}); err != nil {
				return fmt.Errorf("delete metadata: %w", err)
			}
		}
	}
	_, err := s.DB.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: &s.table, Key: marker, ConditionExpression: aws.String(matchVersion), ExpressionAttributeValues: versionValues(v)})
	if err != nil {
		return fmt.Errorf("clear deletion marker: %w", err)
	}
	return nil
}
