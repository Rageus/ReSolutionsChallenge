package handler

import (
	"backend/src/consts"
	"backend/src/database"
	"backend/src/shared"
	"errors"

	"github.com/guregu/dynamo/v2"
)

type GetPacksOutput struct {
	PackValues []int `json:"packValues"`
}

// GetPacks code pretty much explains itself. We just return items from a DB here.
func GetPacks(reqCtx *shared.RequestContext) (*GetPacksOutput, error) {
	var item database.ConfigTableSchema
	err := reqCtx.AppContext.ConfigTable.Get("pk", database.PKPackValues).
		Consistent(true). //use consistent read to avoid edge cases on page load
		One(reqCtx.Context, &item)

	//by default, the DB entry is missing. In that case, fall back to defaults
	if errors.Is(err, dynamo.ErrNotFound) {
		return &GetPacksOutput{PackValues: consts.DefaultItemValues}, nil
	}
	if err != nil {
		return nil, err
	}

	return &GetPacksOutput{PackValues: item.PackValues}, nil
}
