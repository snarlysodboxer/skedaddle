// Package skedaddle renders side-by-side text visualizations with colored lines
// connecting moved blocks, displayed inline in the terminal using image protocols.
package skedaddle

import (
	"fmt"
	"image/png"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/snarlysodboxer/skedaddle/internal/layout"
	"github.com/snarlysodboxer/skedaddle/internal/render"
	"github.com/snarlysodboxer/skedaddle/internal/terminal"
)

// Move describes a block of lines that moved from one position to another.
// Line numbers are 1-indexed and inclusive.
type Move struct {
	FromStart, FromEnd int // line range in old text
	ToStart, ToEnd     int // line range in new text
}

// CanRenderGraphics probes the terminal for inline image protocol support.
// Consumers should call this to decide whether to use Render or their own fallback.
func CanRenderGraphics() bool {
	return terminal.CanRender()
}

// ClearImages removes all inline images from the terminal.
// Safe to call regardless of protocol.
func ClearImages() {
	terminal.ClearImages()
}

var (
	signalOnce    sync.Once
	signalCleanup chan os.Signal
)

// installSignalHandler sets up a SIGINT/SIGTERM handler that clears images
// before exiting. It is installed automatically on the first Render call
// and is safe to call multiple times.
func installSignalHandler() {
	signalOnce.Do(func() {
		signalCleanup = make(chan os.Signal, 1)
		signal.Notify(signalCleanup, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			<-signalCleanup
			terminal.ClearImages()
			// Re-raise the signal with default handler so the process exits
			// with the correct status.
			signal.Stop(signalCleanup)
			p, _ := os.FindProcess(os.Getpid())
			p.Signal(syscall.SIGINT)
		}()
	})
}

// Render draws a side-by-side visualization with connecting lines for moved blocks
// and displays it inline in the terminal.
func Render(oldText, newText string, moves []Move, w io.Writer, opts ...Option) error {
	if !terminal.CanRender() {
		return fmt.Errorf("skedaddle: no terminal graphics protocol available")
	}

	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	// Query terminal dimensions for proper sizing
	var ts *terminal.TermSize
	if size, err := terminal.GetTermSize(); err == nil {
		ts = &size
	}

	img, err := renderImage(oldText, newText, moves, cfg, ts)
	if err != nil {
		return err
	}

	installSignalHandler()
	return terminal.RenderImage(img, w)
}

// RenderToImage renders the visualization as a PNG image to any io.Writer.
func RenderToImage(oldText, newText string, moves []Move, w io.Writer, opts ...Option) error {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	// Try to get terminal size even for file output, for reasonable defaults
	var ts *terminal.TermSize
	if size, err := terminal.GetTermSize(); err == nil {
		ts = &size
	}

	img, err := renderImage(oldText, newText, moves, cfg, ts)
	if err != nil {
		return err
	}

	return png.Encode(w, img)
}

func renderImage(oldText, newText string, moves []Move, cfg config, termSize *terminal.TermSize) (*render.Image, error) {
	layoutMoves := make([]layout.Move, len(moves))
	for i, m := range moves {
		layoutMoves[i] = layout.Move{
			FromStart: m.FromStart,
			FromEnd:   m.FromEnd,
			ToStart:   m.ToStart,
			ToEnd:     m.ToEnd,
		}
	}

	renderOpts := render.Options{
		FontSize:    cfg.fontSize,
		ColorScheme: render.ColorScheme(cfg.colorScheme),
	}
	if termSize != nil {
		renderOpts.TermPixelW = termSize.PixelW
		renderOpts.TermPixelH = termSize.PixelH
		renderOpts.TermCols = termSize.Cols
		renderOpts.TermRows = termSize.Rows
	}

	// Try progressively fewer context lines to fit the terminal height.
	// If it still doesn't fit at 0 context, render the full image and
	// let it scroll.
	contextLines := cfg.contextLines
	var maxH int
	if termSize != nil && termSize.PixelH > 0 && termSize.Rows > 0 {
		// Leave room for prompt line(s) below
		maxH = termSize.PixelH - (termSize.PixelH / termSize.Rows * 2)
	}

	for contextLines >= 0 {
		result := layout.Compute(oldText, newText, layoutMoves, layout.Options{
			ContextLines:      contextLines,
			CollapseUnchanged: cfg.collapseUnchanged,
		})

		img, err := render.RenderImage(result, renderOpts)
		if err != nil {
			return nil, err
		}

		if maxH == 0 || img.Bounds().Dy() <= maxH || contextLines == 0 {
			return img, nil
		}

		contextLines--
	}

	// Unreachable, but satisfy the compiler
	result := layout.Compute(oldText, newText, layoutMoves, layout.Options{
		ContextLines:      0,
		CollapseUnchanged: cfg.collapseUnchanged,
	})
	return render.RenderImage(result, renderOpts)
}
