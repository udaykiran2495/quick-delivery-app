package main

import (
	"log"
	"quick-delivery-app/internal/server"
)

func main() {
	srv := server.New()
	log.Fatal(srv.Start())
}