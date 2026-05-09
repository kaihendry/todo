package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	dynamotypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const partitionValue = "TODO"

type dynamoStore struct {
	client *dynamodb.Client
	table  string
}

type dynamoItem struct {
	PK        string `dynamodbav:"PK"`
	SK        string `dynamodbav:"SK"`
	Text      string `dynamodbav:"Text"`
	Done      bool   `dynamodbav:"Done"`
	CreatedAt string `dynamodbav:"CreatedAt"`
}

func newDynamoStore(ctx context.Context, table string) (*dynamoStore, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}
	return &dynamoStore{client: dynamodb.NewFromConfig(cfg), table: table}, nil
}

func (s *dynamoStore) List(ctx context.Context) ([]Todo, error) {
	out, err := s.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(s.table),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]dynamotypes.AttributeValue{
			":pk": &dynamotypes.AttributeValueMemberS{Value: partitionValue},
		},
		ScanIndexForward: aws.Bool(true),
	})
	if err != nil {
		return nil, fmt.Errorf("dynamodb query: %w", err)
	}
	todos := make([]Todo, 0, len(out.Items))
	for _, raw := range out.Items {
		var it dynamoItem
		if err := attributevalue.UnmarshalMap(raw, &it); err != nil {
			return nil, fmt.Errorf("unmarshal: %w", err)
		}
		ts, err := time.Parse(time.RFC3339Nano, it.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("parse CreatedAt: %w", err)
		}
		todos = append(todos, Todo{ID: it.SK, Text: it.Text, Done: it.Done, CreatedAt: ts})
	}
	return todos, nil
}

func (s *dynamoStore) Get(ctx context.Context, id string) (Todo, error) {
	out, err := s.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.table),
		Key: map[string]dynamotypes.AttributeValue{
			"PK": &dynamotypes.AttributeValueMemberS{Value: partitionValue},
			"SK": &dynamotypes.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return Todo{}, fmt.Errorf("dynamodb get: %w", err)
	}
	if out.Item == nil {
		return Todo{}, ErrNotFound
	}
	var it dynamoItem
	if err := attributevalue.UnmarshalMap(out.Item, &it); err != nil {
		return Todo{}, fmt.Errorf("unmarshal: %w", err)
	}
	ts, err := time.Parse(time.RFC3339Nano, it.CreatedAt)
	if err != nil {
		return Todo{}, fmt.Errorf("parse CreatedAt: %w", err)
	}
	return Todo{ID: it.SK, Text: it.Text, Done: it.Done, CreatedAt: ts}, nil
}

func (s *dynamoStore) Add(ctx context.Context, t Todo) error {
	item := dynamoItem{
		PK:        partitionValue,
		SK:        t.ID,
		Text:      t.Text,
		Done:      t.Done,
		CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	_, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.table),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(SK)"),
	})
	if err != nil {
		var ccfe *dynamotypes.ConditionalCheckFailedException
		if errors.As(err, &ccfe) {
			return fmt.Errorf("ulid collision for id %s", t.ID)
		}
		return fmt.Errorf("dynamodb put: %w", err)
	}
	return nil
}

func (s *dynamoStore) Toggle(ctx context.Context, id string, done bool) error {
	_, err := s.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(s.table),
		Key: map[string]dynamotypes.AttributeValue{
			"PK": &dynamotypes.AttributeValueMemberS{Value: partitionValue},
			"SK": &dynamotypes.AttributeValueMemberS{Value: id},
		},
		ConditionExpression: aws.String("attribute_exists(SK)"),
		UpdateExpression:    aws.String("SET Done = :v"),
		ExpressionAttributeValues: map[string]dynamotypes.AttributeValue{
			":v": &dynamotypes.AttributeValueMemberBOOL{Value: done},
		},
	})
	if err != nil {
		var ccfe *dynamotypes.ConditionalCheckFailedException
		if errors.As(err, &ccfe) {
			return ErrNotFound
		}
		return fmt.Errorf("dynamodb update: %w", err)
	}
	return nil
}

func (s *dynamoStore) Delete(ctx context.Context, id string) error {
	_, err := s.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(s.table),
		Key: map[string]dynamotypes.AttributeValue{
			"PK": &dynamotypes.AttributeValueMemberS{Value: partitionValue},
			"SK": &dynamotypes.AttributeValueMemberS{Value: id},
		},
		ConditionExpression: aws.String("attribute_exists(SK)"),
	})
	if err != nil {
		var ccfe *dynamotypes.ConditionalCheckFailedException
		if errors.As(err, &ccfe) {
			return ErrNotFound
		}
		return fmt.Errorf("dynamodb delete: %w", err)
	}
	return nil
}
