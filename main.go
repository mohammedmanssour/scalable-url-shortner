package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/SentimensRG/ctx/sigctx"
	"mohammedmanssour.me/tinyurl/router"
	"mohammedmanssour.me/tinyurl/utils"
	"mohammedmanssour.me/tinyurl/zookeeper"
)

func main() {
	config, err := utils.LoadConfig(".")
	if err != nil {
		log.Fatal(err)
	}

	zooKeeper, err := zookeeper.NewZooKeeper(config.ShardsConfigPath)
	if err != nil {
		log.Fatal(err)
	}

	if err := zooKeeper.Start(); err != nil {
		log.Fatal(err)
	}
	defer zooKeeper.Close()

	serverCtx, stopServer := context.WithCancel(context.Background())
	ctx := zookeeper.WithZooKeeper(utils.WithConfig(serverCtx, config), zooKeeper)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.Port),
		Handler: router.Router(ctx),
	}

	stopSignal := sigctx.New()

	go func() {
		<-stopSignal.Done()
		fmt.Println("Stop Signal Received")

		// Shutdown signal with grace period of 30 seconds
		shutdownCtx, cancelShowdownCtx := context.WithTimeout(serverCtx, 30*time.Second)
		defer cancelShowdownCtx()

		go func() {
			<-shutdownCtx.Done()
			if shutdownCtx.Err() == context.DeadlineExceeded {
				log.Fatal("graceful shutdown timed out.. forcing exit.")
			}
		}()

		// Trigger graceful shutdown
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			fmt.Printf("Shutdown server error %s\n", err)
			log.Fatal(err)
		}
		stopServer()
	}()

	fmt.Printf("Running app in env %s and port %d\n", config.AppEnv, config.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Listen and Serv server error %s\n", err)
	}

	<-serverCtx.Done()
}
