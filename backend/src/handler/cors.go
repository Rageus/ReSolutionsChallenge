package handler

// CorsHeaders returns CORS headers for browser cross-origin requests (e.g. frontend on another port).
func CorsHeaders() map[string]string {
	return map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	}
}
