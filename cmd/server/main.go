package main

import (
	"log"
	"net/http"

	"kvstore/internal/api"
	"kvstore/internal/cluster"
	"kvstore/internal/store"
)

func main() {
	kv := store.New()
	node := cluster.NewNode("node-1")
	handler := api.NewHandler(kv)
	mux := http.NewServeMux()

	handler.Register(mux)

	addr := ":8080"

	log.Printf("server starting: node=%s addr=%s keys=%d", node.ID(), addr, kv.Len())

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
