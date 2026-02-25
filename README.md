# md

A minimal CLI for rendering Markdown files directly in your terminal.

```
md <file>
```

## Install

Requires Go 1.24+.

```sh
go install github.com/immannino/md@latest
```

The `md` binary will be placed in your `$GOPATH/bin` (or `$HOME/go/bin` by default). Make sure that directory is on your `$PATH`.

## Usage

```sh
md README.md
md docs/guide.md
```

Output is automatically fitted to the current terminal width. If stdout is not a terminal (e.g. piped), it falls back to 80 columns.

## Features

- Formatted headings, bold, italic, and inline code
- Fenced code blocks with syntax highlighting
- Tables, blockquotes, and lists
- Basic HTML passthrough
- Automatic terminal-width detection

## License

MIT
