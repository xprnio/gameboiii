package main

import (
	"log"
	"os"

	"github.com/xprnio/gameboiii/internal/cartridge"
)

func main() {
	args := os.Args[1:]
	
	if len(args) < 1 {
		log.Fatal("Missing ROM file")
	}

	filepath := args[0]

	log.Printf("Loading ROM file: %s...\n", filepath)
	_, err := cartridge.LoadFrom(filepath)
	if err != nil {
		log.Fatalf("Error loading ROM: %s\n", err)
	}
}
