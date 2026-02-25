package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	markdown "github.com/MichaelMure/go-term-markdown"
	"github.com/urfave/cli/v3"
	"golang.org/x/term"
)

const defaultWidth = 80

func termWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return defaultWidth
	}
	return w
}

func main() {
	cmd := &cli.Command{
		Name:      "md",
		Usage:     "Render a Markdown file in the terminal",
		ArgsUsage: "<file>",
		Action: func(ctx context.Context, c *cli.Command) error {
			if c.Args().Len() == 0 {
				return cli.Exit("error: file argument required", 1)
			}

			path := filepath.Clean(c.Args().Get(0))
			source, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("reading %s: %w", path, err)
			}

			result := markdown.Render(string(source), termWidth(), 6)
			_, err = os.Stdout.Write(result)
			return err
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
