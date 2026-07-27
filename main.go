package main

import (
	"log"
	"os"

	"comx.com/golang-base-project/cmd"
)

func main() {
	if err := cmd.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
