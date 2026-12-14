package main

import (
	"log"
	"net/http"
	"time"

	"Shopez/api"
)

func main() {
	servidor := &http.Server{
		Addr:              ":8080",
		Handler:           api.NuevoServidor().Rutas(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("ShopEZ escuchando en http://localhost:8080")
	log.Fatal(servidor.ListenAndServe())
}
