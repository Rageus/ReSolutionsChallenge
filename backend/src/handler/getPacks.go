package handler

import (
	"backend/src/shared"
)

type GetPacksOutput struct{}

func GetPacks(reqCtx *shared.RequestContext) (*GetPacksOutput, error) {
	//GetPacks from DB

	return &GetPacksOutput{}, nil
}
