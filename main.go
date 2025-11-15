package main

import (
	"gimo.com/golang-base-project/cmd"
	"log"
	"os"
)

func main() {
	if err := cmd.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
