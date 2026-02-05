package main

import (
	"log"
	"myk3s/pkg/apiserver"
	"myk3s/pkg/store"
)

func main() {
    s, err := store.NewSqliteStore("k3s.db")
    if err != nil {
        log.Fatalf("Failed to initialize store: %v", err)
    }

    server := apiserver.NewServer(s)

    log.Println("K3s API Server is running on :8080")
    server.Run(":8080")
}