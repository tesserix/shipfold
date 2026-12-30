package main

import (
	"github.com/tesserix/shipfold/internal/console"
	"github.com/tesserix/shipfold/internal/server"
)

func main() {
	server.Run(console.Handler)
}
