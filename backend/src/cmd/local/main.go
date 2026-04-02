package main

import (
	"backend/src/handler"
	"backend/src/local"
	"backend/src/shared"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
)

const maxBodyBytes = int64(6291556)

var appCtx *shared.AppContext

func init() {
	appContext, err := local.NewAppContext()

	if err != nil {
		log.Fatalf("initialization failed: %s", err.Error())
	}

	appCtx = appContext

	fmt.Println("finished initializing")
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handle(w, r)
	})
	log.Fatal(http.ListenAndServe(":9091", nil))
}

func handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	body, err := io.ReadAll(r.Body)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	request := shared.NewRequestContext(context.Background(), r.Method, r.URL.Path, string(body), appCtx)
	response := handler.Router(request)

	w.WriteHeader(response.StatusCode)

	if _, err := io.WriteString(w, response.Body); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
