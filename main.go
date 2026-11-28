package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("wrote artifacts/")
}

func run() error {
	if err := os.MkdirAll("artifacts", 0o755); err != nil {
		return err
	}
	_, err := generateStaticScene()
	if err != nil {
		return err
	}
	return nil
}
