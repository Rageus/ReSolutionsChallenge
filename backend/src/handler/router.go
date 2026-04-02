package handler

import (
	"backend/src/shared"
	"fmt"
	"net/http"
)

func Router(reqCtx *shared.RequestContext) *shared.ResponseOutput {
	if reqCtx.Method == http.MethodGet {
		if reqCtx.Path == "/getPacks" {
			return HandleGet(reqCtx, GetPacks)
		}
	}
	if reqCtx.Method == http.MethodPost {
		if reqCtx.Path == "/calculatePacks" {
			return HandlePost(reqCtx, CalculatePacks)
		}
		if reqCtx.Path == "/changePacks" {
			return HandlePost(reqCtx, ChangePacks)
		}
	}
	return shared.NewErrorResponse(http.StatusNotFound, fmt.Errorf("%s handler is missing", reqCtx.Path))
}
