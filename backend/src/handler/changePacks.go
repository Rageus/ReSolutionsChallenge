package handler

import (
	"backend/src/database"
	"backend/src/shared"
	"sort"
)

type ChangePacksInput struct {
	//we do not allow empty input or <= 0 values to prevent inconclusive issues with calculate
	PackValues []int `json:"packValues" validate:"min=1,max=100,dive,min=1"`
}
type ChangePacksOutput struct {
	PackValues []int `json:"packValues"`
}

// ChangePacks code pretty much explains itself. We just put items to the DB here.
func ChangePacks(reqCtx *shared.RequestContext, input *ChangePacksInput) (*ChangePacksOutput, error) {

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
