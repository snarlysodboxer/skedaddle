package routing

import (
	"testing"

	"github.com/snarlysodboxer/skedaddle/internal/layout"
)

func TestComputeRoutesEmpty(t *testing.T) {
	routes := ComputeRoutes(nil)
	if len(routes) != 0 {
		t.Errorf("expected 0 routes, got %d", len(routes))
	}
}

func TestComputeRoutesNoOverlap(t *testing.T) {
	conns := []layout.Connection{
		{MoveID: 0, LeftStart: 0, LeftEnd: 2, RightStart: 0, RightEnd: 2},
		{MoveID: 1, LeftStart: 5, LeftEnd: 7, RightStart: 5, RightEnd: 7},
	}
	routes := ComputeRoutes(conns)

	if len(routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(routes))
	}

	// Non-overlapping connections should all be in lane 0
	for _, r := range routes {
		if r.Lane != 0 {
			t.Errorf("move %d: expected lane 0, got %d", r.Connection.MoveID, r.Lane)
		}
	}
}

func TestComputeRoutesOverlap(t *testing.T) {
	conns := []layout.Connection{
		{MoveID: 0, LeftStart: 0, LeftEnd: 5, RightStart: 3, RightEnd: 8},
		{MoveID: 1, LeftStart: 3, LeftEnd: 8, RightStart: 0, RightEnd: 5},
	}
	routes := ComputeRoutes(conns)

	if len(routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(routes))
	}

	// Overlapping connections should be in different lanes
	lanes := make(map[int]bool)
	for _, r := range routes {
		lanes[r.Lane] = true
	}
	if len(lanes) < 2 {
		t.Error("overlapping connections should be in different lanes")
	}
}

func TestMaxLane(t *testing.T) {
	routes := []Route{
		{Lane: 0},
		{Lane: 2},
		{Lane: 1},
	}
	if MaxLane(routes) != 2 {
		t.Errorf("expected max lane 2, got %d", MaxLane(routes))
	}
}
