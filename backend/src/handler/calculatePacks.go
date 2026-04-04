package handler

import (
	"backend/src/consts"
	"backend/src/database"
	"backend/src/shared"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/guregu/dynamo/v2"
)

type CalculatePacksInput struct {
	ItemsOrdered int `json:"itemsOrdered" validate:"min=1"`
}
type CalculatePacksOutput struct {
	Packs       map[int]int `json:"packs"`
	PacksSorted []Pack      `json:"packsSorted"`
}

type Pack struct {
	Pack     int `json:"pack"`
	Quantity int `json:"quantity"`
}

// CalculatePacks see details below.
func CalculatePacks(reqCtx *shared.RequestContext, input *CalculatePacksInput) (*CalculatePacksOutput, error) {

	// while I could have passed these values via input body,
	// I decided the source of truth should always be the DB over some lingering client state.
	var item database.ConfigTableSchema
	err := reqCtx.AppContext.ConfigTable.Get("pk", database.PKPackValues).
		Consistent(true). //use consistent read to avoid edge cases on page load
		One(reqCtx.Context, &item)

	if err != nil && !errors.Is(err, dynamo.ErrNotFound) {
		return nil, err
	}

	if len(item.PackValues) == 0 {
		//in case items were never set in the DB
		item.PackValues = consts.DefaultItemValues
	}

	packArr, err := calculatePacks(item.PackValues, input.ItemsOrdered)
	if err != nil {
		return nil, err
	}
	packMap := make(map[int]int)

	for _, pack := range packArr {
		packMap[pack]++
	}

	packsSorted := make([]Pack, 0, len(packMap))
	for packSize, qty := range packMap {
		packsSorted = append(packsSorted, Pack{Pack: packSize, Quantity: qty})
	}
	sort.Slice(packsSorted, func(i, j int) bool {
		return packsSorted[i].Pack > packsSorted[j].Pack
	})

	return &CalculatePacksOutput{Packs: packMap, PacksSorted: packsSorted}, nil
}

func calculatePacks(packValues []int, itemCount int) ([]int, error) {
	packValuesAsc := make([]int, len(packValues))
	copy(packValuesAsc, packValues)
	sort.Ints(packValuesAsc)

	minPack := packValuesAsc[0]

	var bestPacks []int
	var bestSum int

	packs := []int{minPack}

	for i := 0; i < 1000000; i++ {
		sum := 0
		for _, v := range packs {
			sum += v
		}
		if sum == itemCount {
			return packs, nil
		} else if sum > itemCount {
			if len(bestPacks) == 0 || bestSum > sum {
				bestPacks = make([]int, len(packs))
				copy(bestPacks, packs)

				bestSum = sum
			}

			packs = calcNextBatchSize(packs, minPack)
		} else {
			packs = CalcNextPack(packValuesAsc, packs)
		}

		if itemCount/minPack < len(packs) {
			return bestPacks, nil
		}
	}

	return nil, fmt.Errorf("infinite loop - should never go here")
}

func CalcNextPack(packValuesAsc []int, packs []int) []int {
	minPack := packValuesAsc[0]
	maxPack := packValuesAsc[len(packValuesAsc)-1]

	for i := 0; i < len(packs); i++ {
		if packs[i] == maxPack {
			packs[i] = minPack
		} else {
			packValue := packs[i]
			packIndex := slices.Index(packValuesAsc, packValue)
			nextValue := packValuesAsc[packIndex+1]
			packs[i] = nextValue

			break
		}

		if i == len(packs)-1 {
			return calcNextBatchSize(packs, minPack)
		}
	}

	return packs
}

func calcNextBatchSize(packs []int, minPack int) []int {
	newSizePacks := make([]int, len(packs)+1)
	for i := range newSizePacks {
		newSizePacks[i] = minPack
	}

	return newSizePacks
}
