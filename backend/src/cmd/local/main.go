package main

import (
	"backend/src/handler"
	"backend/src/shared"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

const maxBodyBytes = int64(6291556)

var appCtx *shared.AppContext

func init() {
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, func(options *config.LoadOptions) error {
		options.Credentials = credentials.NewStaticCredentialsProvider("x", "x", "")
		return nil
	})
	if err != nil {
		panic(err.Error())
	}

	db, err := LocalSetupDynamo(ctx, cfg)
	if err != nil {
		panic(err.Error())
	}

	appCtx = &shared.AppContext{
		Context:  ctx,
		DataBase: db,
	}

	fmt.Println("finished initializing")
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handle(w, r)
	})
	log.Fatal(http.ListenAndServe(":9091", nil))
}

func handle(w http.ResponseWriter, r *http.Request) {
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
