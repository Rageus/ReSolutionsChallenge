package handler

import (
	"backend/src/shared"
)

type CalculatePacksInput struct {
	ItemsOrdered int `json:"itemsOrdered"`
}
type CalculatePacksOutput struct {
	Packs map[int]int `json:"packs"`
}

func CalculatePacks(reqCtx *shared.RequestContext, input *CalculatePacksInput) (*CalculatePacksOutput, error) {

	//Sort here to
	//out := make([]int, len(input.PackValues))
	//copy(out, input.PackValues)
	//sort.Ints(out)

	//get values from DB
	//calculate

	return &CalculatePacksOutput{Packs: map[int]int{250: 1}}, nil
}
