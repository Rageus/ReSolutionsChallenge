package handler

import (
	"backend/src/shared"
)

type CalculatePacksInput struct{}
type CalculatePacksOutput struct{}

func CalculatePacks(reqCtx *shared.RequestContext, input *CalculatePacksInput) (*CalculatePacksOutput, error) {

	//get values from DB
	//calculate

	return &CalculatePacksOutput{}, nil
}
