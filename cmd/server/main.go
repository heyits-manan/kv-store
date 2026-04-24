package main

import (
	"log"

	"kvstore/internal/cluster"
	"kvstore/internal/store"
)

func main() {
	kv := store.New()
	node := cluster.NewNode("node-1")

	log.Printf("server starting: node=%s keys=%d", node.ID(), kv.Len())
}
