package handler_test

import (
	"backend/src/consts"
	"backend/src/handler"
	"backend/src/local"
	"backend/src/shared"

	"github.com/stretchr/testify/assert"

	"testing"
)

func TestGetAndSet(t *testing.T) {
	appCtx, err := local.NewAppContext()
	if err != nil {
		t.Fatalf("test full system failed. Is the docker container running? %v", err)
	}

	defer func(appCtx *shared.AppContext) {
		_ = local.ClearAppContext(appCtx)
	}(appCtx)

	reqCtx := shared.NewMockRequestContext(appCtx)

	t.Run("default items", func(t *testing.T) {

		packs, err := handler.GetPacks(reqCtx)
		assert.NoError(t, err)
		assert.Equal(t, packs.PackValues, consts.DefaultItemValues)
	})

	t.Run("custom items", func(t *testing.T) {
		newPacks := []int{100, 200, 300}
		changed, err := handler.ChangePacks(reqCtx, &handler.ChangePacksInput{
			PackValues: newPacks,
		})
		assert.NoError(t, err)
		assert.Equal(t, changed.PackValues, newPacks)

		packs, err := handler.GetPacks(reqCtx)
		assert.NoError(t, err)
		assert.Equal(t, packs.PackValues, newPacks)
	})

	t.Run("illegal empty items", func(t *testing.T) {
		packs, err := handler.GetPacks(reqCtx)
		assert.NoError(t, err)

		var newPacksValues []int
		_, err = handler.ChangePacks(reqCtx, &handler.ChangePacksInput{
			PackValues: newPacksValues,
		})
		assert.Error(t, err)

		newPacks, err := handler.GetPacks(reqCtx)
		assert.NoError(t, err)
		assert.Equal(t, newPacks.PackValues, packs.PackValues)
	})

	t.Run("sorting items", func(t *testing.T) {
		newPacksValues := []int{999, 100, 987, 1}
		changed, err := handler.ChangePacks(reqCtx, &handler.ChangePacksInput{
			PackValues: newPacksValues,
		})
		assert.NoError(t, err)
		assert.Equal(t, changed.PackValues, []int{1, 100, 987, 999})

		newPacks, err := handler.GetPacks(reqCtx)
		assert.NoError(t, err)
		assert.Equal(t, newPacks.PackValues, []int{1, 100, 987, 999})
	})
}

func TestCalculateNext(t *testing.T) {
	arr := []int{1, 2, 3}
	pack := []int{1}
	minPack := arr[0]
	maxPack := arr[len(arr)-1]
	sum := minPack

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{2}, pack)
	assert.Equal(t, 2, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{3}, pack)
	assert.Equal(t, 3, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{1, 1}, pack)
	assert.Equal(t, 2, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{2, 1}, pack)
	assert.Equal(t, 3, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{3, 1}, pack)
	assert.Equal(t, 4, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{1, 2}, pack)
	assert.Equal(t, 3, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{2, 2}, pack)
	assert.Equal(t, 4, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{3, 2}, pack)
	assert.Equal(t, 5, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{1, 3}, pack)
	assert.Equal(t, 4, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{2, 3}, pack)
	assert.Equal(t, 5, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{3, 3}, pack)
	assert.Equal(t, 6, sum)

	pack, sum = handler.CalcNextPack(arr, pack, minPack, maxPack, sum)
	assert.Equal(t, []int{1, 1, 1}, pack)
	assert.Equal(t, 3, sum)
}

func TestCalculate(t *testing.T) {
	appCtx, appErr := local.NewAppContext()
	if appErr != nil {
		t.Fatalf("test full system failed. Is the docker container running? %v", appErr)
	}

	defer func(appCtx *shared.AppContext) {
		_ = local.ClearAppContext(appCtx)
	}(appCtx)

	reqCtx := shared.NewMockRequestContext(appCtx)

	t.Run("default with 1", func(t *testing.T) {
		packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
			ItemsOrdered: 1,
		})
		assert.NoError(t, err)
		assert.Len(t, packs.Packs, 1)
		assert.Equal(t, packs.Packs[250], 1)
		assert.Equal(t, packs.Packs[500], 0)
	})

	t.Run("default with 250", func(t *testing.T) {
		packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
			ItemsOrdered: 250,
		})
		assert.NoError(t, err)
		assert.Len(t, packs.Packs, 1)
		assert.Equal(t, packs.Packs[250], 1)
		assert.NotEqual(t, packs.Packs[500], 1)
	})

	t.Run("default with 251", func(t *testing.T) {
		packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
			ItemsOrdered: 251,
		})
		assert.NoError(t, err)
		assert.Len(t, packs.Packs, 1)
		assert.Equal(t, packs.Packs[500], 1)
		assert.NotEqual(t, packs.Packs[250], 2)
	})

	t.Run("default with 501", func(t *testing.T) {
		packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
			ItemsOrdered: 501,
		})
		assert.NoError(t, err)
		assert.Len(t, packs.Packs, 2)
		assert.Equal(t, packs.Packs[250], 1)
		assert.Equal(t, packs.Packs[500], 1)
		assert.NotEqual(t, packs.Packs[1000], 1)
		assert.NotEqual(t, packs.Packs[250], 3)
	})

	t.Run("default with 12001", func(t *testing.T) {
		packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
			ItemsOrdered: 12001,
		})
		assert.NoError(t, err)
		assert.Len(t, packs.Packs, 3)
		assert.Equal(t, packs.Packs[5000], 2)
		assert.Equal(t, packs.Packs[2000], 1)
		assert.Equal(t, packs.Packs[250], 1)
		assert.NotEqual(t, packs.Packs[5000], 3)
	})

	t.Run("default with 1200001", func(t *testing.T) {
		packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
			ItemsOrdered: 1200001,
		})
		assert.NoError(t, err)
		assert.Len(t, packs.Packs, 3)
		assert.Equal(t, packs.Packs[5000], 102)
		assert.Equal(t, packs.Packs[2000], 1)
		assert.Equal(t, packs.Packs[250], 1)
	})

	t.Run("100,200,202,300", func(t *testing.T) {
		_, errChange := handler.ChangePacks(reqCtx, &handler.ChangePacksInput{
			PackValues: []int{100, 200, 202, 300},
		})
		assert.NoError(t, errChange)

		t.Run("with 501", func(t *testing.T) {
			packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
				ItemsOrdered: 501,
			})
			assert.NoError(t, err)
			assert.Len(t, packs.Packs, 2)
			assert.Equal(t, packs.Packs[300], 1)
			assert.Equal(t, packs.Packs[202], 1)
		})

		//This test caused me to completely rethink the CalculatePacks as loop backwards and % didn't work here.
		t.Run("with 302", func(t *testing.T) {
			packs, err := handler.CalculatePacks(reqCtx, &handler.CalculatePacksInput{
				ItemsOrdered: 302,
			})
			assert.NoError(t, err)
			assert.Len(t, packs.Packs, 2)
			assert.Equal(t, packs.Packs[202], 1)
			assert.Equal(t, packs.Packs[100], 1)
		})
	})

}
