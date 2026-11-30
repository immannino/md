package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"

	markdown "github.com/MichaelMure/go-term-markdown"
	"github.com/fatih/color"
	"github.com/urfave/cli/v3"
	"golang.org/x/term"
)

const (
	defaultWidth   = 80
	defaultPadding = 6
	minTextWidth   = 10
)

// version is overridden by GoReleaser through -ldflags.
var version = "dev"

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

type options struct {
	width   int
	padding int
	color   bool
}

func buildVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

func isTerminal(f *os.File) bool {
	return term.IsTerminal(int(f.Fd()))
}

func termWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return defaultWidth
	}
	return w
}

func useColor(mode string, tty bool) (bool, error) {
	switch mode {
	case "always":
		return true, nil
	case "never":
		return false, nil
	case "auto":
		return tty && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb", nil
	}
	return false, fmt.Errorf("invalid --color %q: want auto, always or never", mode)
}

func render(source []byte, opts options) []byte {
	// The renderer's color library reads this global.
	color.NoColor = !opts.color
	out := markdown.Render(string(source), opts.width, opts.padding)
	if !opts.color {
		// The renderer emits some escape codes regardless of color.NoColor.
		out = ansiPattern.ReplaceAll(out, nil)
	}
	return out
}

func readSource(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	source, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return source, nil
}

// page pipes out through $PAGER, or less if it is unset.
func page(out []byte) error {
	pager := os.Getenv("PAGER")
	if pager == "" {
		pager = "less"
	}
	cmd := exec.Command("sh", "-c", pager)
	cmd.Stdin = bytes.NewReader(out)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// Let less pass color codes through unless the user has set their own flags.
	if _, set := os.LookupEnv("LESS"); !set {
		cmd.Env = append(os.Environ(), "LESS=R")
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("running pager %q: %w", pager, err)
	}
	return nil
}

func run(_ context.Context, c *cli.Command) error {
	paths := c.Args().Slice()
	if len(paths) == 0 {
		if isTerminal(os.Stdin) {
			return errors.New("file argument required (or pipe Markdown to stdin)")
		}
		paths = []string{"-"}
	}

	tty := isTerminal(os.Stdout)
	colored, err := useColor(c.String("color"), tty)
	if err != nil {
		return err
	}

	opts := options{width: c.Int("width"), padding: c.Int("padding"), color: colored}
	if !c.IsSet("width") {
		opts.width = termWidth()
	}
	if opts.padding < 0 {
		return errors.New("--padding cannot be negative")
	}
	if opts.width-opts.padding < minTextWidth {
		return fmt.Errorf("width %d is too narrow for padding %d", opts.width, opts.padding)
	}

	var out bytes.Buffer
	for _, path := range paths {
		source, err := readSource(path)
		if err != nil {
			return err
		}
		out.Write(render(source, opts))
	}

	if c.Bool("pager") && tty {
		return page(out.Bytes())
	}
	_, err = os.Stdout.Write(out.Bytes())
	return err
}

func main() {
	cmd := &cli.Command{
		Name:      "mdpp",
		Usage:     "Pretty-print Markdown in the terminal",
		ArgsUsage: "[file...]",
		Version:   buildVersion(),
		Flags: []cli.Flag{
			&cli.IntFlag{Name: "width", Aliases: []string{"w"}, Usage: "wrap output at `COLUMNS`", DefaultText: "terminal width"},
			&cli.IntFlag{Name: "padding", Aliases: []string{"l"}, Usage: "left padding in `COLUMNS`", Value: defaultPadding},
			&cli.StringFlag{Name: "color", Usage: "`WHEN` to use color: auto, always, never", Value: "auto"},
			&cli.BoolFlag{Name: "pager", Aliases: []string{"p"}, Usage: "view output in $PAGER (default less)"},
		},
		Action: run,
	}

	log.SetFlags(0)
	log.SetPrefix("mdpp: ")
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
