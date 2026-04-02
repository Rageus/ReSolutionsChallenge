package local

import (
	"backend/src/database"
	"backend/src/shared"
	"context"
	"github.com/go-playground/validator/v10"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

func NewAppContext() (*shared.AppContext, error) {
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, func(options *config.LoadOptions) error {
		options.Credentials = credentials.NewStaticCredentialsProvider("x", "x", "")
		return nil
	})
	if err != nil {
		return nil, err
	}

	db, err := SetupDynamo(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &shared.AppContext{
		Context:     ctx,
		DataBase:    db,
		ConfigTable: db.Table(database.ConfigTable),
		Validator:   validator.New(validator.WithRequiredStructEnabled()),
	}, nil
}
