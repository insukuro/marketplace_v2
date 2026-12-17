package main

import (
	"log"
	"os"

	"github.com/insukuro/marketplace_v2/internal/bootstrap"
)

func main() {
	if err := bootstrap.RunApp(os.Getenv("configPath"), bootstrap.RunOrder); err != nil {
		log.Fatal(err)
	}
}
