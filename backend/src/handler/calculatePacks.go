package handler

import (
	"backend/src/consts"
	"backend/src/database"
	"backend/src/shared"
	"errors"
	"fmt"
	"math"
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

// CalculatePacks reads pack sizes from config (defaults if missing) and returns counts.
func CalculatePacks(reqCtx *shared.RequestContext, input *CalculatePacksInput) (*CalculatePacksOutput, error) {
	var cfg database.ConfigTableSchema
	err := reqCtx.AppContext.ConfigTable.Get("pk", database.PKPackValues).
		Consistent(true).
		One(reqCtx.Context, &cfg)
	if err != nil && !errors.Is(err, dynamo.ErrNotFound) {
		return nil, err
	}
	if len(cfg.PackValues) == 0 {
		cfg.PackValues = consts.DefaultItemValues
	}

	flat, err := calculatePacksInternal(cfg.PackValues, input.ItemsOrdered)
	if err != nil {
		return nil, err
	}

	bySize := make(map[int]int)
	for _, size := range flat {
		bySize[size]++
	}

	packsSorted := make([]Pack, 0, len(bySize))
	for size, n := range bySize {
		packsSorted = append(packsSorted, Pack{Pack: size, Quantity: n})
	}
	sort.Slice(packsSorted, func(i, j int) bool {
		return packsSorted[i].Pack > packsSorted[j].Pack
	})

	return &CalculatePacksOutput{Packs: bySize, PacksSorted: packsSorted}, nil
}

// calculatePacksInternal uses DP to get to the goal. This is approach number 3,
// after greedy top to bottom diviation and brute force failed.
func calculatePacksInternal(packValues []int, itemCount int) ([]int, error) {
	// DP is over distinct sizes only; duplicates in config would skew “fewest packs” ties without adding choice.
	seen := make(map[int]struct{}, len(packValues))
	sizes := make([]int, 0, len(packValues))
	for _, p := range packValues {
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			sizes = append(sizes, p)
		}
	}
	sort.Ints(sizes)

	maxP := sizes[len(sizes)-1]
	// Upper bound on total capacity we might need: never worse than covering the order plus a margin
	// from only using the largest pack (safe for the “minimize overshoot” scan below).
	high := itemCount + maxP*len(sizes)
	if high < itemCount {
		return nil, fmt.Errorf("items ordered too large")
	}

	const infinity = math.MaxInt32

	// minPacks[s] = minimum number of packs whose sizes sum to exactly s (unreachable → infinity).
	// prevPack[s] records one optimal last pack size for reconstructing a solution.
	minPacks := make([]int, high+1)
	prevPack := make([]int, high+1)

	for i := range minPacks {
		minPacks[i] = infinity
	}
	minPacks[0] = 0

	for sum := 1; sum <= high; sum++ {
		best := infinity
		var bestSize int
		for _, size := range sizes {
			if sum < size {
				continue
			}
			// Take one pack of this size; remainder sum-size must already be optimal.
			c := minPacks[sum-size] + 1
			if c < best {
				best = c
				bestSize = size
			}
		}
		if best < infinity {
			minPacks[sum] = best
			prevPack[sum] = bestSize
		}
	}

	// Smallest s >= itemCount with a solution minimizes overshoot; minPacks[s] already minimizes pack count for that s.
	target := -1
	for sum := itemCount; sum <= high; sum++ {
		if minPacks[sum] < infinity {
			target = sum
			break
		}
	}
	if target < 0 {
		return nil, fmt.Errorf("cannot fulfill order %d with configured packs", itemCount)
	}

	var out []int
	for sum := target; sum > 0; {
		p := prevPack[sum]
		if p == 0 {
			return nil, fmt.Errorf("internal pack reconstruction error at sum %d", sum)
		}
		out = append(out, p)
		sum -= p
	}
	return out, nil
}
