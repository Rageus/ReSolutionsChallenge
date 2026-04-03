package handler

// CorsHeaders returns CORS headers for browser cross-origin requests (e.g. frontend on another port).
// Without it, cross-origin requests from the browser fail, especially on the local setup.
func CorsHeaders() map[string]string {
	return map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	}
}
