package main

import (
	"fmt"
	"log"

	"mohammedmanssour.me/tinyurl/utils"
)

func main() {
	config, err := utils.LoadConfig(".")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Running app in env %s and port %d", config.AppEnv, config.Port)
}
