package shared

import (
	"context"

	"github.com/guregu/dynamo/v2"
)

type AppContext struct {
	Context     context.Context
	DataBase    *dynamo.DB
	ConfigTable dynamo.Table
}
