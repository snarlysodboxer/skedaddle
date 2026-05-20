package render

import (
	"fmt"
	"image"
	"image/color"

	"github.com/fogleman/gg"
	"github.com/snarlysodboxer/skedaddle/internal/layout"
	"github.com/snarlysodboxer/skedaddle/internal/routing"
)

// ColorScheme controls colors for dark or light terminal backgrounds.
type ColorScheme int

const (
	ColorSchemeDark ColorScheme = iota
	ColorSchemeLight
)

// Options configures image rendering.
type Options struct {
	FontSize    float64
	ColorScheme ColorScheme
	TermPixelW  int
	TermPixelH  int
	TermCols    int
	TermRows    int
}

// Image wraps image.RGBA to satisfy image.Image.
type Image struct {
	*image.RGBA
}

var moveColors = []color.RGBA{
	{0xFF, 0x6B, 0x6B, 0xFF}, // red
	{0x4E, 0xCD, 0xC4, 0xFF}, // teal
	{0xFF, 0xE6, 0x6D, 0xFF}, // yellow
	{0xA8, 0xE6, 0xCF, 0xFF}, // green
	{0xFF, 0x8B, 0x94, 0xFF}, // salmon
	{0x6C, 0x5C, 0xE7, 0xFF}, // purple
	{0xFD, 0xCB, 0x6E, 0xFF}, // gold
	{0x74, 0xB9, 0xFF, 0xFF}, // blue
}

func RenderImage(result layout.Result, opts Options) (*Image, error) {
	var targetW float64
	if opts.TermPixelW > 0 {
		targetW = float64(opts.TermPixelW)
	}
	if targetW == 0 {
		targetW = 1920
	}

	// Find max line number for gutter sizing
	maxLineNum := 0
	for _, ll := range result.LeftLines {
		if ll.LineNum > maxLineNum {
			maxLineNum = ll.LineNum
		}
	}
	for _, rl := range result.RightLines {
		if rl.LineNum > maxLineNum {
			maxLineNum = rl.LineNum
		}
	}
	if maxLineNum == 0 {
		maxLineNum = 1
	}
	gutterDigits := len(fmt.Sprintf("%d", maxLineNum))
	gutterChars := gutterDigits + 2

	// Font size — pick 14pt default, compute max chars per panel
	fontSize := 14.0
	if opts.FontSize > 0 {
		fontSize = opts.FontSize
	}
	approxCharW := fontSize * 0.6
	gapWidth := 20.0 // small gap between panels
	paddingChars := 6 // left/right margins
	overhead := float64(gutterChars*2+paddingChars)*approxCharW + gapWidth
	maxCharsPerPanel := int((targetW - overhead) / 2 / approxCharW)
	if maxCharsPerPanel < 40 {
		maxCharsPerPanel = 40
	}

	// Find longest line per side, capped
	maxLeftLen := 0
	maxRightLen := 0
	for _, ll := range result.LeftLines {
		if len(ll.Text) > maxLeftLen {
			maxLeftLen = len(ll.Text)
		}
	}
	for _, rl := range result.RightLines {
		if len(rl.Text) > maxRightLen {
			maxRightLen = len(rl.Text)
		}
	}
	if maxLeftLen > maxCharsPerPanel {
		maxLeftLen = maxCharsPerPanel
	}
	if maxRightLen > maxCharsPerPanel {
		maxRightLen = maxCharsPerPanel
	}

	face, err := loadFont(fontSize)
	if err != nil {
		return nil, fmt.Errorf("loading font: %w", err)
	}
	defer face.Close()

	metrics := face.Metrics()
	lineHeight := float64(metrics.Height.Round()) + 2

	tmpDC := gg.NewContext(1, 1)
	tmpDC.SetFontFace(face)
	charWidth, _ := tmpDC.MeasureString("M")
	if charWidth == 0 {
		charWidth = fontSize * 0.6
	}

	gutterWidth := float64(gutterChars) * charWidth
	padding := 16.0
	headerHeight := lineHeight + 4
	leftPanelWidth := gutterWidth + float64(maxLeftLen)*charWidth
	rightPanelWidth := gutterWidth + float64(maxRightLen)*charWidth

	// Total width: just enough to fit both panels with a small gap.
	// Don't expand to fill terminal width — keep it compact.
	actualGap := gapWidth
	totalWidth := padding + leftPanelWidth + actualGap + rightPanelWidth + padding
	if totalWidth > targetW {
		// If content is wider than terminal, it'll be what it is
		// (text is already truncated to maxCharsPerPanel)
		totalWidth = targetW
	}

	// Height: taller side determines image height
	leftRows := len(result.LeftLines)
	rightRows := len(result.RightLines)
	maxRows := leftRows
	if rightRows > maxRows {
		maxRows = rightRows
	}
	totalHeight := padding + headerHeight + float64(maxRows)*lineHeight + padding
	if totalHeight < 100 {
		totalHeight = 100
	}

	dc := gg.NewContext(int(totalWidth), int(totalHeight))
	dc.SetFontFace(face)

	// Background
	if opts.ColorScheme == ColorSchemeLight {
		dc.SetColor(color.RGBA{255, 255, 255, 255})
	} else {
		dc.SetColor(color.RGBA{30, 30, 30, 255})
	}
	dc.Clear()

	textColor := color.RGBA{220, 220, 220, 255}
	gutterColor := color.RGBA{100, 100, 100, 255}
	elideColor := color.RGBA{80, 80, 80, 255}
	if opts.ColorScheme == ColorSchemeLight {
		textColor = color.RGBA{30, 30, 30, 255}
		gutterColor = color.RGBA{140, 140, 140, 255}
		elideColor = color.RGBA{180, 180, 180, 255}
	}

	leftX := padding
	rightX := padding + leftPanelWidth + actualGap
	topY := padding + headerHeight
	baselineOffset := float64(metrics.Ascent.Round())

	// Headers
	headerColor := color.RGBA{180, 180, 180, 255}
	if opts.ColorScheme == ColorSchemeLight {
		headerColor = color.RGBA{80, 80, 80, 255}
	}
	dc.SetColor(headerColor)
	dc.DrawString("Before", leftX, padding+baselineOffset)
	dc.DrawString("After", rightX, padding+baselineOffset)

	// Draw left side
	for row := 0; row < leftRows; row++ {
		y := topY + float64(row)*lineHeight + baselineOffset
		ll := result.LeftLines[row]

		if ll.MoveID >= 0 {
			mc := moveColors[ll.MoveID%len(moveColors)]
			dc.SetColor(mc)
			dc.SetLineWidth(3)
			barY := topY + float64(row)*lineHeight
			dc.DrawLine(leftX, barY, leftX, barY+lineHeight)
			dc.Stroke()
		}

		if ll.IsElide {
			dc.SetColor(elideColor)
			dc.DrawString("···", leftX+gutterWidth, y)
		} else {
			dc.SetColor(gutterColor)
			dc.DrawString(fmt.Sprintf("%*d ", gutterDigits, ll.LineNum), leftX, y)
			if ll.MoveID >= 0 {
				dc.SetColor(moveColors[ll.MoveID%len(moveColors)])
			} else {
				dc.SetColor(textColor)
			}
			dc.DrawString(truncateStr(ll.Text, maxCharsPerPanel), leftX+gutterWidth, y)
		}
	}

	// Draw right side
	for row := 0; row < rightRows; row++ {
		y := topY + float64(row)*lineHeight + baselineOffset
		rl := result.RightLines[row]

		if rl.MoveID >= 0 {
			mc := moveColors[rl.MoveID%len(moveColors)]
			dc.SetColor(mc)
			dc.SetLineWidth(3)
			barY := topY + float64(row)*lineHeight
			dc.DrawLine(rightX, barY, rightX, barY+lineHeight)
			dc.Stroke()
		}

		if rl.IsElide {
			dc.SetColor(elideColor)
			dc.DrawString("···", rightX+gutterWidth, y)
		} else {
			dc.SetColor(gutterColor)
			dc.DrawString(fmt.Sprintf("%*d ", gutterDigits, rl.LineNum), rightX, y)
			if rl.MoveID >= 0 {
				dc.SetColor(moveColors[rl.MoveID%len(moveColors)])
			} else {
				dc.SetColor(textColor)
			}
			dc.DrawString(truncateStr(rl.Text, maxCharsPerPanel), rightX+gutterWidth, y)
		}
	}

	// Precompute the pixel width of each line's text for connection endpoints
	leftTextEndX := make([]float64, leftRows)
	for i, ll := range result.LeftLines {
		txt := truncateStr(ll.Text, maxCharsPerPanel)
		w, _ := dc.MeasureString(txt)
		leftTextEndX[i] = leftX + gutterWidth + w + 4
	}
	rightTextStartX := make([]float64, rightRows)
	for i := range result.RightLines {
		rightTextStartX[i] = rightX + gutterWidth - 4
	}

	// Connection lines — from end of left text to start of right text
	routes := routing.ComputeRoutes(result.Connections)

	for _, route := range routes {
		conn := route.Connection
		mc := moveColors[route.ColorIndex%len(moveColors)]
		dc.SetColor(color.RGBA{mc.R, mc.G, mc.B, 200})
		dc.SetLineWidth(2)

		// Use the midpoint row of each block
		leftMidRow := (conn.LeftStart + conn.LeftEnd) / 2
		rightMidRow := (conn.RightStart + conn.RightEnd) / 2
		if leftMidRow >= leftRows {
			leftMidRow = leftRows - 1
		}
		if rightMidRow >= rightRows {
			rightMidRow = rightRows - 1
		}

		x1 := leftTextEndX[leftMidRow]
		y1 := topY + float64(leftMidRow)*lineHeight + lineHeight/2
		x2 := rightTextStartX[rightMidRow]
		y2 := topY + float64(rightMidRow)*lineHeight + lineHeight/2

		// S-curve directly between text edges
		cx := (x1 + x2) / 2
		dc.MoveTo(x1, y1)
		dc.CubicTo(cx, y1, cx, y2, x2, y2)
		dc.Stroke()

		// Dots at endpoints
		dc.SetColor(mc)
		dc.DrawCircle(x1, y1, 3)
		dc.Fill()
		dc.DrawCircle(x2, y2, 3)
		dc.Fill()

		// Bracket on left side
		if conn.LeftEnd > conn.LeftStart {
			// Use the max text end X across the block for the bracket
			bracketX := leftTextEndX[conn.LeftStart]
			for r := conn.LeftStart; r <= conn.LeftEnd && r < leftRows; r++ {
				if leftTextEndX[r] > bracketX {
					bracketX = leftTextEndX[r]
				}
			}
			dc.SetColor(color.RGBA{mc.R, mc.G, mc.B, 200})
			dc.SetLineWidth(1.5)
			dc.DrawLine(bracketX, topY+float64(conn.LeftStart)*lineHeight+lineHeight/2,
				bracketX, topY+float64(conn.LeftEnd)*lineHeight+lineHeight/2)
			dc.Stroke()
		}

		// Bracket on right side
		if conn.RightEnd > conn.RightStart {
			bracketX := rightTextStartX[conn.RightStart]
			dc.SetColor(color.RGBA{mc.R, mc.G, mc.B, 200})
			dc.SetLineWidth(1.5)
			dc.DrawLine(bracketX, topY+float64(conn.RightStart)*lineHeight+lineHeight/2,
				bracketX, topY+float64(conn.RightEnd)*lineHeight+lineHeight/2)
			dc.Stroke()
		}
	}

	return &Image{dc.Image().(*image.RGBA)}, nil
}

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "…"
	}
	return s[:maxLen-1] + "…"
}
