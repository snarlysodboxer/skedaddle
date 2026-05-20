// Package layout computes the layout of two texts with moves.
package layout

import "strings"

// Move describes a block of lines that moved from one position to another.
type Move struct {
	FromStart, FromEnd int // line range in old text (1-indexed, inclusive)
	ToStart, ToEnd     int // line range in new text (1-indexed, inclusive)
}

// Options controls layout behavior.
type Options struct {
	ContextLines      int
	CollapseUnchanged bool
}

// LayoutLine represents a single line in the laid-out output.
type LayoutLine struct {
	LineNum int    // original line number (1-indexed), 0 for collapse markers
	Text    string // line content
	IsElide bool   // true if this is a "..." collapse marker
	MoveID  int    // index into moves slice, -1 if not part of a move
}

// Connection describes a visual connection between moved blocks.
type Connection struct {
	MoveID     int // index into the original moves slice
	LeftStart  int // Y row on left side (0-indexed into LeftLines)
	LeftEnd    int // Y row on left side (inclusive)
	RightStart int // Y row on right side
	RightEnd   int // Y row on right side (inclusive)
}

// Result holds the complete layout output.
type Result struct {
	LeftLines   []LayoutLine
	RightLines  []LayoutLine
	Connections []Connection
}

// Compute produces an independent layout of each side (no gap padding)
// and connections mapping moved blocks between them.
func Compute(oldText, newText string, moves []Move, opts Options) Result {
	oldLines := splitLines(oldText)
	newLines := splitLines(newText)

	oldMoveIDs := classifyLines(oldLines, moves, true)
	newMoveIDs := classifyLines(newLines, moves, false)

	// Build each side independently — no alignment, no gaps
	left := buildSideLines(oldLines, oldMoveIDs)
	right := buildSideLines(newLines, newMoveIDs)

	// Context collapsing on each side independently
	if opts.CollapseUnchanged && opts.ContextLines >= 0 {
		left = collapseSide(left, opts.ContextLines)
		right = collapseSide(right, opts.ContextLines)
	}

	// Build connections: map move IDs to row ranges on each side
	connections := buildConnections(left, right, moves)

	return Result{
		LeftLines:   left,
		RightLines:  right,
		Connections: connections,
	}
}

func splitLines(text string) []string {
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func classifyLines(lines []string, moves []Move, isOld bool) []int {
	ids := make([]int, len(lines))
	for i := range ids {
		ids[i] = -1
	}
	for mi, m := range moves {
		var start, end int
		if isOld {
			start, end = m.FromStart, m.FromEnd
		} else {
			start, end = m.ToStart, m.ToEnd
		}
		for ln := start; ln <= end; ln++ {
			idx := ln - 1
			if idx >= 0 && idx < len(lines) {
				ids[idx] = mi
			}
		}
	}
	return ids
}

func buildSideLines(lines []string, moveIDs []int) []LayoutLine {
	result := make([]LayoutLine, len(lines))
	for i, text := range lines {
		result[i] = LayoutLine{
			LineNum: i + 1,
			Text:    text,
			MoveID:  moveIDs[i],
		}
	}
	return result
}

// collapseSide collapses long unchanged runs on a single side.
func collapseSide(lines []LayoutLine, contextLines int) []LayoutLine {
	if contextLines < 0 || len(lines) == 0 {
		return lines
	}

	// Find runs of unchanged lines (MoveID == -1, not elide)
	type run struct{ start, end int }
	var runs []run
	runStart := -1

	for i, ll := range lines {
		if ll.MoveID == -1 && !ll.IsElide {
			if runStart == -1 {
				runStart = i
			}
		} else {
			if runStart != -1 {
				runs = append(runs, run{runStart, i - 1})
				runStart = -1
			}
		}
	}
	if runStart != -1 {
		runs = append(runs, run{runStart, len(lines) - 1})
	}

	minRunLen := 2*contextLines + 1
	keep := make([]bool, len(lines))
	elideAt := make([]bool, len(lines))
	for i := range keep {
		keep[i] = true
	}

	for _, r := range runs {
		runLen := r.end - r.start + 1
		if runLen <= minRunLen {
			continue
		}
		hideStart := r.start + contextLines
		hideEnd := r.end - contextLines
		for i := hideStart; i <= hideEnd; i++ {
			keep[i] = false
		}
		elideAt[hideStart] = true
	}

	var result []LayoutLine
	for i := range lines {
		if elideAt[i] {
			result = append(result, LayoutLine{IsElide: true, MoveID: -1})
		}
		if keep[i] {
			result = append(result, lines[i])
		}
	}
	return result
}

func buildConnections(left, right []LayoutLine, moves []Move) []Connection {
	type bounds struct {
		leftStart, leftEnd   int
		rightStart, rightEnd int
		foundLeft, foundRight bool
	}

	bm := make(map[int]*bounds)
	for i := range moves {
		bm[i] = &bounds{}
	}

	for row, ll := range left {
		if ll.MoveID >= 0 {
			b := bm[ll.MoveID]
			if !b.foundLeft {
				b.leftStart = row
				b.foundLeft = true
			}
			b.leftEnd = row
		}
	}

	for row, rl := range right {
		if rl.MoveID >= 0 {
			b := bm[rl.MoveID]
			if !b.foundRight {
				b.rightStart = row
				b.foundRight = true
			}
			b.rightEnd = row
		}
	}

	var conns []Connection
	for mi := range moves {
		b := bm[mi]
		if b.foundLeft && b.foundRight {
			conns = append(conns, Connection{
				MoveID:     mi,
				LeftStart:  b.leftStart,
				LeftEnd:    b.leftEnd,
				RightStart: b.rightStart,
				RightEnd:   b.rightEnd,
			})
		}
	}

	return conns
}
