package main

import (
	"github.com/tesserix/shipfold/internal/notes"
	"github.com/tesserix/shipfold/internal/server"
)

func main() {
	server.Run(notes.Handler)
}
