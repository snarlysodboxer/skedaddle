package skedaddle

import (
	"bytes"
	"testing"
)

func TestRenderToImage(t *testing.T) {
	oldText := "a: 1\nb: 2\nc: 3"
	newText := "b: 2\na: 1\nc: 3"
	moves := []Move{
		{FromStart: 1, FromEnd: 1, ToStart: 2, ToEnd: 2},
		{FromStart: 2, FromEnd: 2, ToStart: 1, ToEnd: 1},
	}

	var buf bytes.Buffer
	err := RenderToImage(oldText, newText, moves, &buf)
	if err != nil {
		t.Fatalf("RenderToImage failed: %v", err)
	}

	if buf.Len() == 0 {
		t.Error("RenderToImage produced empty output")
	}

	// Check PNG magic bytes
	magic := buf.Bytes()[:4]
	if magic[0] != 0x89 || magic[1] != 'P' || magic[2] != 'N' || magic[3] != 'G' {
		t.Error("output does not start with PNG magic bytes")
	}
}

func TestRenderToImageNoMoves(t *testing.T) {
	text := "a: 1\nb: 2"
	var buf bytes.Buffer
	err := RenderToImage(text, text, nil, &buf)
	if err != nil {
		t.Fatalf("RenderToImage with no moves failed: %v", err)
	}
	if buf.Len() == 0 {
		t.Error("RenderToImage produced empty output")
	}
}

func TestRenderToImageEmpty(t *testing.T) {
	var buf bytes.Buffer
	err := RenderToImage("", "", nil, &buf)
	if err != nil {
		t.Fatalf("RenderToImage with empty text failed: %v", err)
	}
}
