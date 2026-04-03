package handler

import (
	"backend/src/shared"
	"fmt"
	"net/http"
)

// Router is the shared "entry point". All cmd/*/main.go entry points lead here.
func Router(reqCtx *shared.RequestContext) *shared.ResponseOutput {
	if reqCtx.Method == http.MethodGet {
		if reqCtx.Path == "/getPacks" { //using `if` instead of router map to keep things simple.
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
