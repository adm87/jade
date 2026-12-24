package cli

import (
	"flag"
	"fmt"
)

// Args holds the game's command line options.
type Args struct {
	root string
}

// Root returns the project root directory.
func (a Args) Root() string {
	return a.root
}

// ParseArgs parses the command line arguments, not including the program name.
// It returns flag.ErrHelp when -h or -help is passed.
func ParseArgs(args []string) (*Args, error) {
	var a Args

	fs := flag.NewFlagSet("game", flag.ContinueOnError)
	fs.StringVar(&a.root, "root", ".", "project root containing content/assets")

	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("parse args: %w", err)
	}
	return &a, nil
}
