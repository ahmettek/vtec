package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ahmettek/vtec/cmd/api/routes"
	"github.com/ahmettek/vtec/pkg/vtec"
	"github.com/ahmettek/vtec/pkg/vtec/storage"
)

func main() {

	mux := http.NewServeMux()

	v := vtec.New(vtec.Options{
		SyncInternal: 10000,
		Storage: &storage.FileStore{
			FileName: "keyvalue-store.json",
		},
	})

	routes.AddRoutes(mux, v)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status": "ok"}`)
	})

	log.Println("Server is ready to handle requests at :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}

