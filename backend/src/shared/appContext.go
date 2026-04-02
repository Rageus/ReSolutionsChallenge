package shared

import (
	"context"
	"github.com/go-playground/validator/v10"

	"github.com/guregu/dynamo/v2"
)

type AppContext struct {
	Context     context.Context
	DataBase    *dynamo.DB
	ConfigTable dynamo.Table
	Validator   *validator.Validate
}
