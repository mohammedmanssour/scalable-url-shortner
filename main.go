package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"mohammedmanssour.me/tinyurl/router"
	"mohammedmanssour.me/tinyurl/utils"
)

func main() {
	config, err := utils.LoadConfig(".")
	if err != nil {
		log.Fatal(err)
	}

	ctx := utils.WithConfig(context.Background(), config)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.Port),
		Handler: router.Router(ctx),
	}

	fmt.Printf("Running app in env %s and port %d", config.AppEnv, config.Port)
	log.Fatal(server.ListenAndServe())
}
