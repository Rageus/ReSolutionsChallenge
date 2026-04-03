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

func GetPacks(reqCtx *shared.RequestContext) (*GetPacksOutput, error) {
	var item database.ConfigTableSchema
	err := reqCtx.AppContext.ConfigTable.Get("pk", database.PKPackValues).
		Consistent(true).
		One(reqCtx.Context, &item)

	if errors.Is(err, dynamo.ErrNotFound) {
		return &GetPacksOutput{PackValues: consts.DefaultItemValues}, nil
	}
	if err != nil {
		return nil, err
	}

	return &GetPacksOutput{PackValues: item.PackValues}, nil
}
