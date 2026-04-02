package handler

import (
	"backend/src/shared"
)

type ChangePacksInput struct{}
type ChangePacksOutput struct{}

func ChangePacks(reqCtx *shared.RequestContext, input *ChangePacksInput) (*ChangePacksOutput, error) {
	//store values in DB

	return &ChangePacksOutput{}, nil
}
