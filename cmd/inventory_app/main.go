package main

import (
	"log"
	"os"

	"github.com/insukuro/marketplace_v2/config"
	"github.com/insukuro/marketplace_v2/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		log.Fatal(err)
	}
	if err := bootstrap.RunInventory(cfg); err != nil {
		log.Fatal(err)
	}
}
