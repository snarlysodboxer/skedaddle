package layout

import (
	"testing"
)

func TestSplitLines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"empty", "", 0},
		{"single line", "hello", 1},
		{"two lines", "hello\nworld", 2},
		{"trailing newline", "hello\nworld\n", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitLines(tt.input)
			if len(got) != tt.expected {
				t.Errorf("splitLines(%q) got %d lines, want %d", tt.input, len(got), tt.expected)
			}
		})
	}
}

func TestClassifyLines(t *testing.T) {
	lines := []string{"a", "b", "c", "d", "e"}
	moves := []Move{
		{FromStart: 2, FromEnd: 3, ToStart: 4, ToEnd: 5},
	}

	got := classifyLines(lines, moves, true)
	expected := []int{-1, 0, 0, -1, -1}
	for i, v := range got {
		if v != expected[i] {
			t.Errorf("classifyLines old side: index %d got %d, want %d", i, v, expected[i])
		}
	}

	got = classifyLines(lines, moves, false)
	expected = []int{-1, -1, -1, 0, 0}
	for i, v := range got {
		if v != expected[i] {
			t.Errorf("classifyLines new side: index %d got %d, want %d", i, v, expected[i])
		}
	}
}

func TestComputeSimpleSwap(t *testing.T) {
	oldText := "a: 1\nb: 2\nc: 3"
	newText := "b: 2\na: 1\nc: 3"
	moves := []Move{
		{FromStart: 1, FromEnd: 1, ToStart: 2, ToEnd: 2},
		{FromStart: 2, FromEnd: 2, ToStart: 1, ToEnd: 1},
	}

	result := Compute(oldText, newText, moves, Options{ContextLines: 3, CollapseUnchanged: false})

	if len(result.Connections) != 2 {
		t.Fatalf("expected 2 connections, got %d", len(result.Connections))
	}

	// Each side should have 3 lines (no gaps)
	if len(result.LeftLines) != 3 {
		t.Errorf("expected 3 left lines, got %d", len(result.LeftLines))
	}
	if len(result.RightLines) != 3 {
		t.Errorf("expected 3 right lines, got %d", len(result.RightLines))
	}
}

func TestComputeNoMoves(t *testing.T) {
	text := "a: 1\nb: 2\nc: 3"
	result := Compute(text, text, nil, Options{ContextLines: 3, CollapseUnchanged: false})

	if len(result.Connections) != 0 {
		t.Errorf("expected 0 connections, got %d", len(result.Connections))
	}
	if len(result.LeftLines) != 3 {
		t.Errorf("expected 3 left lines, got %d", len(result.LeftLines))
	}
}

func TestCollapseUnchanged(t *testing.T) {
	// 10 unchanged lines, move, 10 unchanged lines
	old := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\nmoved-a\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20"
	new := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\nmoved-b\n11\n12\n13\n14\n15\n16\n17\n18\n19\n20"
	moves := []Move{
		{FromStart: 11, FromEnd: 11, ToStart: 11, ToEnd: 11},
	}

	result := Compute(old, new, moves, Options{ContextLines: 2, CollapseUnchanged: true})

	// Should have elide markers
	elideCount := 0
	for _, ll := range result.LeftLines {
		if ll.IsElide {
			elideCount++
		}
	}
	if elideCount == 0 {
		t.Error("expected elide markers in collapsed output, got none")
	}

	// Should be shorter than 21 lines
	if len(result.LeftLines) >= 21 {
		t.Errorf("expected fewer than 21 left lines, got %d", len(result.LeftLines))
	}
}

func TestIndependentSides(t *testing.T) {
	// Old has 5 lines, new has 3 lines (2 were removed)
	oldText := "a\nb\nc\nd\ne"
	newText := "a\nc\ne"

	result := Compute(oldText, newText, nil, Options{CollapseUnchanged: false})

	if len(result.LeftLines) != 5 {
		t.Errorf("expected 5 left lines, got %d", len(result.LeftLines))
	}
	if len(result.RightLines) != 3 {
		t.Errorf("expected 3 right lines, got %d", len(result.RightLines))
	}
}
