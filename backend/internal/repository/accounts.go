package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/jaedentyy/cloudfolio/backend/internal/portfolio"
	"time"
)

// Account is private to the login boundary.
type Account struct {
	UserID  string `dynamodbav:"userId"`
	Email   string `dynamodbav:"email"`
	Salt    []byte `dynamodbav:"salt"`
	Hash    []byte `dynamodbav:"passwordHash"`
	Version int64  `dynamodbav:"sessionVersion"`
}

// Session expires independently of background TTL cleanup.
type Session struct {
	UserID    string `dynamodbav:"userId"`
	CSRF      string `dynamodbav:"csrfToken"`
	Version   int64  `dynamodbav:"sessionVersion"`
	Expires   int64  `dynamodbav:"expiresAt"`
	VerifyKey []byte `dynamodbav:"verifyKey"`
}

// ErrEmail indicates an existing normalized email lock.
var ErrEmail = errors.New("email_taken")

func (s *Storage) lookup(ctx context.Context, k item, out any) error {
	r, e := s.DB.GetItem(ctx, &dynamodb.GetItemInput{TableName: &s.table, Key: k, ConsistentRead: aws.Bool(true)})
	if e != nil {
		return fmt.Errorf("lookup: %w", e)
	}
	if r.Item == nil {
		return portfolio.ErrMissing
	}
	return attributevalue.UnmarshalMap(r.Item, out)
}

// Register reserves the address and profile together.
func (s *Storage) Register(ctx context.Context, a Account) error {
	data, e := attributevalue.MarshalMap(a)
	if e != nil {
		return e
	}
	data["PK"] = str("USER#" + a.UserID)
	data["SK"] = str("PROFILE")
	data["createdAt"] = number(time.Now().Unix())
	lock := key("EMAIL#"+a.Email, "LOCK")
	lock["userId"] = str(a.UserID)
	put := func(i item) write {
		return write{Put: &types.Put{TableName: &s.table, Item: i, ConditionExpression: aws.String("attribute_not_exists(PK)")}}
	}
	return s.transact(ctx, []write{put(lock), put(data)}, []error{ErrEmail, portfolio.ErrConflict})
}

// AccountByEmail resolves the registration lock.
func (s *Storage) AccountByEmail(ctx context.Context, email string) (Account, error) {
	var a Account
	if err := s.lookup(ctx, key("EMAIL#"+email, "LOCK"), &a); err != nil {
		return a, err
	}
	return s.Account(ctx, a.UserID)
}

// Account reads the current revocation version.
func (s *Storage) Account(ctx context.Context, id string) (Account, error) {
	var a Account
	err := s.lookup(ctx, ownerKey(id, "PROFILE"), &a)
	return a, err
}

// PutSession keys the session by a digest of the signed cookie.
func (s *Storage) PutSession(ctx context.Context, hash string, session Session) error {
	data, err := attributevalue.MarshalMap(session)
	if err != nil {
		return err
	}
	data["PK"] = str("SESSION#" + hash)
	data["SK"] = str("SESSION")
	_, err = s.DB.PutItem(ctx, &dynamodb.PutItemInput{TableName: &s.table, Item: data})
	return err
}

// ChangePassword stores the new hash and the caller's new session together.
// The raised version revokes every older session. A password change or global
// sign-out that finished first makes this one fail instead of overwriting it.
func (s *Storage) ChangePassword(ctx context.Context, a Account, hash string, session Session) error {
	data, err := attributevalue.MarshalMap(session)
	if err != nil {
		return err
	}
	data["PK"] = str("SESSION#" + hash)
	data["SK"] = str("SESSION")
	profile := &types.Update{
		TableName: &s.table, Key: ownerKey(a.UserID, "PROFILE"),
		UpdateExpression:    aws.String("SET salt = :salt, passwordHash = :hash, sessionVersion = :next"),
		ConditionExpression: aws.String("sessionVersion = :current"),
		ExpressionAttributeValues: item{
			":salt": &types.AttributeValueMemberB{Value: a.Salt}, ":hash": &types.AttributeValueMemberB{Value: a.Hash},
			":next": number(a.Version), ":current": number(a.Version - 1),
		},
	}
	return s.transact(ctx, []write{{Update: profile}, {Put: &types.Put{TableName: &s.table, Item: data}}}, []error{portfolio.ErrConflict})
}

// Session reads a token by digest.
func (s *Storage) Session(ctx context.Context, hash string) (Session, error) {
	var a Session
	err := s.lookup(ctx, key("SESSION#"+hash, "SESSION"), &a)
	return a, err
}

// Revoke invalidates one cookie or the whole user's current generation.
func (s *Storage) Revoke(ctx context.Context, id, hash string, all bool) error {
	if all {
		_, err := s.DB.UpdateItem(ctx, &dynamodb.UpdateItemInput{TableName: &s.table, Key: ownerKey(id, "PROFILE"), UpdateExpression: aws.String("ADD sessionVersion :one"), ConditionExpression: aws.String("attribute_exists(PK)"), ExpressionAttributeValues: item{":one": number(1)}})
		return err
	}
	_, err := s.DB.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: &s.table, Key: key("SESSION#"+hash, "SESSION")})
	return err
}
