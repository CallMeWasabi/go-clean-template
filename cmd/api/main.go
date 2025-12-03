package main

import (
	"github.com/CallMeWasabi/go-clean-template/cmd/api/di"
	"github.com/CallMeWasabi/go-clean-template/internal/config"
)

func main() {
	config.InitLog("DEBUG")

	server := di.InitializeAPI()
	server.Start()
}
