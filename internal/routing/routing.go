// Package routing assigns lanes and computes curve paths for connection lines.
package routing

import (
	"sort"

	"github.com/snarlysodboxer/skedaddle/internal/layout"
)

// Route describes a routed connection with its assigned lane.
type Route struct {
	Connection layout.Connection
	Lane       int     // lane index (0 = closest to text, higher = further out)
	ColorIndex int     // index into color palette
}

// ComputeRoutes assigns lanes to connections to minimize visual overlap.
func ComputeRoutes(connections []layout.Connection) []Route {
	if len(connections) == 0 {
		return nil
	}

	routes := make([]Route, len(connections))
	for i, conn := range connections {
		routes[i] = Route{
			Connection: conn,
			ColorIndex: conn.MoveID,
		}
	}

	// Sort by the vertical span midpoint
	sort.Slice(routes, func(i, j int) bool {
		mi := verticalMidpoint(routes[i].Connection)
		mj := verticalMidpoint(routes[j].Connection)
		return mi < mj
	})

	// Greedy lane assignment: for each route, pick the innermost lane
	// that doesn't vertically overlap with any other route in that lane.
	type laneEntry struct {
		minY, maxY int
	}
	lanes := make(map[int][]laneEntry)

	for i := range routes {
		minY, maxY := verticalExtent(routes[i].Connection)
		lane := 0
		for {
			fits := true
			for _, entry := range lanes[lane] {
				if overlaps(minY, maxY, entry.minY, entry.maxY) {
					fits = false
					break
				}
			}
			if fits {
				break
			}
			lane++
		}
		routes[i].Lane = lane
		lanes[lane] = append(lanes[lane], laneEntry{minY, maxY})
	}

	return routes
}

// MaxLane returns the highest lane index used.
func MaxLane(routes []Route) int {
	max := 0
	for _, r := range routes {
		if r.Lane > max {
			max = r.Lane
		}
	}
	return max
}

func verticalMidpoint(c layout.Connection) float64 {
	leftMid := float64(c.LeftStart+c.LeftEnd) / 2.0
	rightMid := float64(c.RightStart+c.RightEnd) / 2.0
	return (leftMid + rightMid) / 2.0
}

func verticalExtent(c layout.Connection) (int, int) {
	minY := c.LeftStart
	if c.RightStart < minY {
		minY = c.RightStart
	}
	maxY := c.LeftEnd
	if c.RightEnd > maxY {
		maxY = c.RightEnd
	}
	return minY, maxY
}

func overlaps(aMin, aMax, bMin, bMax int) bool {
	return aMin <= bMax && bMin <= aMax
}
