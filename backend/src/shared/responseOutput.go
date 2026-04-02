package shared

type ResponseOutput struct {
	StatusCode int
	Body       string
}

func NewBodyResponse(statusCode int, body string) *ResponseOutput {
	return &ResponseOutput{
		StatusCode: statusCode,
		Body:       body,
	}
}

func NewErrorResponse(statusCode int, err error) *ResponseOutput {
	return &ResponseOutput{
		StatusCode: statusCode,
		Body:       err.Error(),
	}
}
