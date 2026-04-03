package local

import (
	"backend/src/database"
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/guregu/dynamo/v2"
)

func SetupDynamo(ctx context.Context, cfg aws.Config) (*dynamo.DB, error) {
	endpoint := os.Getenv("DYNAMO_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:8010"
	}

	dbConfig := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.Credentials = credentials.NewStaticCredentialsProvider("local", "local", "")
		o.Region = "us-east-1"
		o.BaseEndpoint = aws.String(endpoint)

	})

	db := dynamo.NewFromIface(dbConfig)

	err := db.CreateTable("ConfigTable", database.ConfigTableSchema{}).OnDemand(true).Wait(ctx)
	if err != nil {
		//continue on this error as the table might still be there after restarting the container.
		var riu *types.ResourceInUseException
		if !errors.As(err, &riu) {
			return nil, fmt.Errorf("waiting for table failed: %s, %w", endpoint, err)
		}
	}

	log.Println("local dynamo: ConfigTable ready and seeded")
	return db, nil
}
