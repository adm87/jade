package main

import (
	"errors"
	"flag"
	"log"
	"os"

	"github.com/adm87/jade/cmd/game/cli"
	"github.com/adm87/jade/internal/game"
)

func main() {
	args, err := cli.ParseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		log.Fatal(err)
	}
	if err := game.Boot(args); err != nil {
		log.Fatal(err)
	}
}
