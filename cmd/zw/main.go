package main

import (
	"log"

	"github.com/apzelos/zw/internal/command"
)

func main() {
	if err := command.Execute(); err != nil {
		log.Fatal(err)
	}
}
