package shared

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type JsonRequest[Tout any] struct {
	Context context.Context
	Method  string
	Url     string
	Header  http.Header
	Body    any
}

func NewJsonRequest[Tout any](ctx context.Context, method, url string, body any) *JsonRequest[Tout] {
	header := make(http.Header)
	header.Set("Content-Type", "application/json")

	return &JsonRequest[Tout]{
		Context: ctx,
		Method:  method,
		Url:     url,
		Header:  header,
		Body:    body,
	}
}

func (o *JsonRequest[Tout]) SendJsonRequest() (*Tout, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	inputBytes, err := json.Marshal(o.Body)

	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(o.Context, o.Method, o.Url, bytes.NewBuffer(inputBytes))

	if err != nil {
		return nil, err
	}

	if o.Header != nil {
		httpReq.Header = o.Header
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 && resp.StatusCode < 600 {
		return nil, fmt.Errorf("%v %s", resp.StatusCode, string(b))
	}

	var output Tout
	err = json.Unmarshal(b, &output)

	if err != nil {
		return nil, err
	}

	return &output, nil
}
