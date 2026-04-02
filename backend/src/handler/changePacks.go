package handler

import (
	"backend/src/consts"
	"backend/src/database"
	"backend/src/shared"
	"sort"
)

type ChangePacksInput struct {
	PackValues []int `json:"packValues" validate:"max=100, dive,min=1"`
}
type ChangePacksOutput struct {
	PackValues []int `json:"packValues"`
}

func ChangePacks(reqCtx *shared.RequestContext, input *ChangePacksInput) (*ChangePacksOutput, error) {
	if len(input.PackValues) == 0 {
		input.PackValues = consts.DefaultItemValues
	}

	// Sort for nicer client side listing and DB inspection
	out := make([]int, len(input.PackValues))
	copy(out, input.PackValues)
	sort.Ints(out)

	item := database.ConfigTableSchema{
		PK:         database.PKPackValues,
		PackValues: out,
	}

	err := reqCtx.AppContext.ConfigTable.Put(item).Run(reqCtx.Context)
	if err != nil {
		return nil, err
	}

	return &ChangePacksOutput{PackValues: out}, nil
}
