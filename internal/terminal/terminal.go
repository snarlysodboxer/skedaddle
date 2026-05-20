package terminal

import (
	"fmt"
	"image"
	"io"
	"os"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/blacktop/go-termimg"
)

var (
	initOnce   sync.Once
	graphicsOK bool
)

func init() {
	// SKEDADDLE_PROTOCOL lets users override auto-detection for terminals
	// where it fails (e.g., Kitty or WezTerm inside tmux).
	// Valid values: kitty, sixel, iterm2
	if proto := os.Getenv("SKEDADDLE_PROTOCOL"); proto != "" {
		if os.Getenv("TERMIMG_BYPASS_DETECTION") == "" {
			os.Setenv("TERMIMG_BYPASS_DETECTION", strings.ToLower(proto))
		}
	}
}

func detectOnce() {
	initOnce.Do(func() {
		proto := termimg.DetectProtocol()
		graphicsOK = proto != termimg.Unsupported && proto != termimg.Halfblocks
	})
}

// CanRender checks if the terminal supports inline image display
// via Kitty, Sixel, or iTerm2 protocols.
func CanRender() bool {
	detectOnce()
	return graphicsOK
}

// TermSize holds terminal dimensions in both characters and pixels.
type TermSize struct {
	Cols, Rows     int
	PixelW, PixelH int
}

// GetTermSize queries the terminal for its dimensions using TIOCGWINSZ.
func GetTermSize() (TermSize, error) {
	type winsize struct {
		Row, Col       uint16
		Xpixel, Ypixel uint16
	}
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(os.Stdout.Fd()),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 {
		return TermSize{}, fmt.Errorf("TIOCGWINSZ failed: %v", errno)
	}
	return TermSize{
		Cols:   int(ws.Col),
		Rows:   int(ws.Row),
		PixelW: int(ws.Xpixel),
		PixelH: int(ws.Ypixel),
	}, nil
}

// RenderImage displays an image inline in the terminal using the best
// available graphics protocol.
func RenderImage(img image.Image, w io.Writer) error {
	if !CanRender() {
		return fmt.Errorf("no terminal graphics protocol available")
	}

	ti := termimg.New(img)
	// Use ScaleNone — we already generated the image at the right pixel
	// dimensions for the terminal. Letting go-termimg scale it causes
	// blurriness and incorrect sizing (especially through tmux).
	output, err := ti.Scale(termimg.ScaleNone).Render()
	if err != nil {
		return fmt.Errorf("rendering terminal image: %w", err)
	}

	_, err = fmt.Fprint(w, output)
	return err
}

// ClearImages removes all inline images from the terminal.
// Safe to call regardless of protocol — non-Kitty terminals ignore the sequence.
func ClearImages() {
	termimg.ClearAll()
}
