# skedaddle

A Go library for rendering side-by-side text visualizations with colored lines connecting moved blocks, displayed inline in the terminal using image protocols (Kitty, Sixel, iTerm2).

**Work in progress** — the API and rendering are under development.

## What it does

Given two versions of a text and a list of moves describing which line ranges changed position, skedaddle renders a graphical side-by-side view with smooth curves connecting each moved block from its old position to its new position.

## API

```go
package skedaddle

type Move struct {
	FromStart, FromEnd int // line range in old text (1-indexed, inclusive)
	ToStart, ToEnd     int // line range in new text (1-indexed, inclusive)
}

// Check if the terminal supports inline graphics.
func CanRenderGraphics() bool

// Render inline in the terminal.
func Render(oldText, newText string, moves []Move, w io.Writer, opts ...Option) error

// Render as a PNG image to any io.Writer.
func RenderToImage(oldText, newText string, moves []Move, w io.Writer, opts ...Option) error
```

## Terminal support

Auto-detection works for most terminals when not inside tmux. Inside tmux, set `SKEDADDLE_PROTOCOL` to your terminal's protocol:

```bash
export SKEDADDLE_PROTOCOL=kitty  # Kitty, Ghostty, WezTerm
export SKEDADDLE_PROTOCOL=sixel  # WezTerm, foot, xterm, mlterm
export SKEDADDLE_PROTOCOL=iterm2 # iTerm2
```

For Sixel through tmux, tmux must be built with `--enable-sixel` (available since tmux 3.4), and `allow-passthrough` must be enabled in your tmux config.

## License

Apache License 2.0
