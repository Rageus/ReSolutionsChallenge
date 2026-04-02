package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/guregu/dynamo/v2"
)

// configTableSchema is only for CreateTable DDL; attribute names must match items you store.
type configTableSchema struct {
	PK         string    `dynamo:"pk,hash"`
	ItemValues []float64 `dynamo:"itemValues"`
}

func LocalSetupDynamo(ctx context.Context, cfg aws.Config) (*dynamo.DB, error) {
	dbConfig := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.Credentials = credentials.NewStaticCredentialsProvider("local", "local", "")
		o.Region = "us-east-1"
		o.BaseEndpoint = aws.String(os.Getenv("AWS_ENDPOINT_URL"))

	})

	db := dynamo.NewFromIface(dbConfig)

	defaultValues := configTableSchema{
		PK:         "defaultValues",
		ItemValues: []float64{250, 500, 1000, 2000, 5000},
	}

	err := db.CreateTable("ConfigTable", defaultValues).OnDemand(true).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("waiting for table failed: %w", err)
	}

	err = db.Table("ConfigTable").Put(defaultValues).Run(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}
