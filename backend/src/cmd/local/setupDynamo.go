package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/guregu/dynamo/v2"
)

func LocalSetupDynamo(ctx context.Context, cfg aws.Config) (*dynamo.DB, error) {
	dbConfig := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.Credentials = credentials.NewStaticCredentialsProvider("local", "local", "")
		o.Region = "us-east-1"
		o.BaseEndpoint = aws.String(os.Getenv("AWS_ENDPOINT_URL"))

	})

	tableName := aws.String("ConfigTable")

	input := &dynamodb.CreateTableInput{
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("pk"),
				AttributeType: "S",
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("pk"),
				KeyType:       "HASH",
			},
		},
		TableName:   tableName,
		BillingMode: types.BillingModePayPerRequest,
	}

	_, err := dbConfig.CreateTable(ctx, input)

	w := dynamodb.NewTableExistsWaiter(dbConfig)

	err = w.Wait(ctx, &dynamodb.DescribeTableInput{TableName: tableName}, 5*time.Second)

	if err != nil {
		return nil, fmt.Errorf("Waiting for table failed: %s\n", err.Error())
	}

	return dynamo.NewFromIface(dbConfig), nil
}
