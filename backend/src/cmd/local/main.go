package main

import (
	"backend/src/handler"
	"backend/src/shared"
	"context"
	"io"
	"log"
	"net/http"
)

const maxBodyBytes = int64(6291556)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handle(w, r)
	})
	log.Fatal(http.ListenAndServe(":9090", nil))
}

func handle(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	request := shared.NewRequestContext(context.Background(), r.Method, r.URL.Path, string(body))
	response := handler.Router(request)

	w.WriteHeader(response.StatusCode)

	if _, err := io.WriteString(w, response.Body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
