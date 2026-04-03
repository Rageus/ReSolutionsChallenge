package handler

import (
	"backend/src/consts"
	"backend/src/database"
	"backend/src/shared"
	"errors"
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
		item.PackValues = consts.DefaultItemValues
	}

	//TODO rewrite and document
	packValuesDesc := make([]int, len(item.PackValues))
	copy(packValuesDesc, item.PackValues)
	sort.Sort(sort.Reverse(sort.IntSlice(packValuesDesc)))

	remaining := input.ItemsOrdered
	packCounts := make(map[int]int)

	for _, packSize := range packValuesDesc {
		n := remaining / packSize
		if n > 0 {
			packCounts[packSize] = n
			remaining -= n * packSize
		}
	}

	if remaining > 0 {
		//remaining is always < the lowest pack value at this point
		//can we "upgrade" a pack?
		lowest := packValuesDesc[len(packValuesDesc)-1]

		upgradableAddPack := lowest
		upgradableSubPack := 0
		upgradableLowest := lowest

		// len - 1 to prevent IndexOutOfRange
		for i := 0; i < len(packValuesDesc)-1; i++ {
			packSize := packValuesDesc[i]
			nextLowerSize := packValuesDesc[i+1]

			if packCounts[nextLowerSize] > 0 && packSize-nextLowerSize <= upgradableLowest {
				upgradableAddPack = packSize
				upgradableSubPack = nextLowerSize
				upgradableLowest = packSize - nextLowerSize
			}
		}

		//if anything still remaining, then give out lowest pack
		packCounts[upgradableAddPack]++

		if upgradableSubPack > 0 {
			packsLeft := packCounts[upgradableSubPack] - 1

			if packsLeft == 0 {
				delete(packCounts, upgradableSubPack)
			} else {
				packCounts[upgradableSubPack] = packsLeft
			}
		}
	}

	packsSorted := make([]Pack, 0, len(packCounts))
	for packSize, qty := range packCounts {
		packsSorted = append(packsSorted, Pack{Pack: packSize, Quantity: qty})
	}
	sort.Slice(packsSorted, func(i, j int) bool {
		return packsSorted[i].Pack > packsSorted[j].Pack
	})

	return &CalculatePacksOutput{Packs: packCounts, PacksSorted: packsSorted}, nil
}
