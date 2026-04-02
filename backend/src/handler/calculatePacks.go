package handler

import (
	"backend/src/consts"
	"backend/src/database"
	"backend/src/shared"
	"errors"
	"github.com/guregu/dynamo/v2"
	"sort"
)

type CalculatePacksInput struct {
	ItemsOrdered int `json:"itemsOrdered" validate:"min=1"`
}
type CalculatePacksOutput struct {
	Packs map[int]int `json:"packs"`
}

func CalculatePacks(reqCtx *shared.RequestContext, input *CalculatePacksInput) (*CalculatePacksOutput, error) {
	var item database.ConfigTableSchema
	err := reqCtx.AppContext.ConfigTable.Get("pk", database.PKPackValues).
		Consistent(true).
		One(reqCtx.Context, &item)

	if err != nil && !errors.Is(err, dynamo.ErrNotFound) {
		return nil, err
	}

	if len(item.PackValues) == 0 {
		item.PackValues = consts.DefaultItemValues
	}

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

	//remaining is always < lowest pack value at this point
	//can we "upgrade" a package?
	lowest := packValuesDesc[len(packValuesDesc)-1]

	//this only makes sense if the upgrade wouldn't add more packages than a lowest package
	//251: 250 -> 500 y
	//251: 250 -> 499 y
	//251: 250 -> 501 n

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

	// if value packValue[i]++ and packValue[i+1]--

	if remaining > 0 {
		//if anything still remaining, then give out lowest package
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

	return &CalculatePacksOutput{Packs: packCounts}, nil
}
