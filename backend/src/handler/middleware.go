package handler

import (
	"backend/src/shared"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime/debug"
)

type HandleInputOutputFunc[TIn any, TOut any] func(reqCtx *shared.RequestContext, input *TIn) (*TOut, error)
type HandleOutputFunc[TOut any] func(reqCtx *shared.RequestContext) (*TOut, error)

// HandleGet uses internal middleware which deals with input validation, JSON body serialization and error handling
// It is more convenient to use than duplicating the code for each handler.
func HandleGet[TOut any](reqCtx *shared.RequestContext, handler HandleOutputFunc[TOut]) *shared.ResponseOutput {
	return handleRequestInternal(reqCtx, func(reqCtx *shared.RequestContext, input *any) (*TOut, error) {
		return handler(reqCtx)
	})
}

// HandlePost uses internal middleware which deals with input validation, JSON body serialization and error handling
// It is more convenient to use than duplicating the code for each handler.
func HandlePost[TIn any, TOut any](reqCtx *shared.RequestContext, handler HandleInputOutputFunc[TIn, TOut]) *shared.ResponseOutput {
	return handleRequestInternal(reqCtx, handler)
}

func handleRequestInternal[TIn any, TOut any](reqCtx *shared.RequestContext, handler HandleInputOutputFunc[TIn, TOut]) (resp *shared.ResponseOutput) {
	defer func() {
		if r := recover(); r != nil {
			reqCtx.Logger.Error("handler panic",
				"panic", r,
				"path", reqCtx.Path,
				"stack", string(debug.Stack()),
			)
			resp = shared.NewErrorResponse(http.StatusInternalServerError, fmt.Errorf("internal server error"))
		}
	}()

	var input TIn
	if len(reqCtx.Body) > 0 {
		if err := json.Unmarshal([]byte(reqCtx.Body), &input); err != nil {
			reqCtx.Logger.Error("invalid JSON body", "path", reqCtx.Path, "body_len", len(reqCtx.Body), "err", err)
			return shared.NewErrorResponse(http.StatusBadRequest, fmt.Errorf("%s: invalid JSON body", reqCtx.Path))
		}
	}

	// GET typically has no JSON body; handlers ignore input. Validator rejects nil struct.
	if len(reqCtx.Body) > 0 || reqCtx.Method != http.MethodGet {
		if err := reqCtx.AppContext.Validator.Struct(input); err != nil {
			reqCtx.Logger.Error("validation failed", "path", reqCtx.Path, "err", err)
			return shared.NewErrorResponse(http.StatusUnprocessableEntity, fmt.Errorf("%s: validation failed: %w", reqCtx.Path, err))
		}
	}

	output, err := handler(reqCtx, &input)

	if err != nil {
		reqCtx.Logger.Error("handler returned error", "path", reqCtx.Path, "err", err)
		return shared.NewErrorResponse(http.StatusInternalServerError, fmt.Errorf("%s error while handling request body: %w", reqCtx.Path, err))
	}

	outputByte, err := json.Marshal(output)

	if err != nil {
		reqCtx.Logger.Error("marshalling output failed", "path", reqCtx.Path, "err", err)
		return shared.NewErrorResponse(http.StatusInternalServerError, fmt.Errorf("%s error while marshaling output: %w", reqCtx.Path, err))
	}

	reqCtx.Logger.Info("request passed", "path", reqCtx.Path)
	return shared.NewBodyResponse(http.StatusOK, string(outputByte))
}
