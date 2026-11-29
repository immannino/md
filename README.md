# mdpp

A small CLI for pretty-printing Markdown directly in your terminal.

```
mdpp [options] [file...]
```

## Install

Requires Go 1.26+.

```sh
go install github.com/immannino/mdpp@latest
```

The `mdpp` binary will be placed in your `$GOPATH/bin` (or `$HOME/go/bin` by default). Make sure that directory is on your `$PATH`.

## Usage

```sh
mdpp README.md
mdpp README.md docs/guide.md   # several files, one after another
cat README.md | mdpp           # read from stdin ("-" also works)
mdpp -p README.md              # scroll in a pager
mdpp -w 100 -l 2 README.md     # fixed width, smaller left padding
```

| Option            | Default        | Description                                  |
| ----------------- | -------------- | -------------------------------------------- |
| `-w`, `--width`   | terminal width | Wrap output at this many columns             |
| `-l`, `--padding` | 6              | Left padding in columns                      |
| `--color`         | `auto`         | `auto`, `always` or `never`                  |
| `-p`, `--pager`   | off            | View output in `$PAGER` (`less` if unset)    |
| `-v`, `--version` |                | Print the version                            |

If stdout is not a terminal (e.g. piped), width falls back to 80 columns and color is turned off. `auto` also honors `NO_COLOR`.

## Features

- Formatted headings, bold, italic, and inline code
- Fenced code blocks with syntax highlighting
- Tables, blockquotes, and lists
- Basic HTML passthrough
- Automatic terminal-width detection

## License

MIT
