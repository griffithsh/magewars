package game_test

import (
	"testing"

	"github.com/griffithsh/magewars/internal/game"
)

func TestNavGrid_LineOfSight(t *testing.T) {
	// 5x5 grid, 64x64 tiles
	grid := game.NewCustomNavGrid(5, 5, 64, 64)

	// Open grid: (0,0) center to (4,4) center should have clear line of sight
	from := grid.TileToWorld(0, 0)
	to := grid.TileToWorld(4, 4)

	if !grid.HasLineOfSight(from, to, 16.0) {
		t.Fatalf("expected clear line of sight on empty grid")
	}

	// Place an obstacle in the middle at (2, 2)
	grid.SetSolid(2, 2, true)

	if grid.HasLineOfSight(from, to, 16.0) {
		t.Fatalf("expected line of sight to be blocked by solid tile at (2, 2)")
	}

	// Line from (0, 0) to (0, 4) should still be clear
	toVertical := grid.TileToWorld(0, 4)
	if !grid.HasLineOfSight(from, toVertical, 16.0) {
		t.Fatalf("expected line of sight to (0, 4) along unblocked column to be clear")
	}
}

func TestNavGrid_FindPathAroundObstacle(t *testing.T) {
	// 5x5 grid, 64x64 tiles
	grid := game.NewCustomNavGrid(5, 5, 64, 64)

	// Block middle column from y=1 to y=3
	grid.SetSolid(2, 1, true)
	grid.SetSolid(2, 2, true)
	grid.SetSolid(2, 3, true)

	// Start at (1, 2) [left of wall], target at (3, 2) [right of wall]
	start := grid.TileToWorld(1, 2)
	goal := grid.TileToWorld(3, 2)

	path := grid.FindPath(start, goal)
	if len(path) == 0 {
		t.Fatalf("expected to find path around obstacle, got empty path")
	}

	// Ensure no waypoint in the path is inside the wall
	for i, wp := range path {
		tx, ty := grid.WorldToTile(wp)
		if grid.IsSolid(tx, ty) {
			t.Fatalf("waypoint %d (%f, %f) at tile (%d, %d) is solid!", i, wp.X, wp.Y, tx, ty)
		}
	}

	// Last waypoint should be the goal
	last := path[len(path)-1]
	if last.X != goal.X || last.Y != goal.Y {
		t.Fatalf("expected last waypoint to be goal (%f, %f), got (%f, %f)", goal.X, goal.Y, last.X, last.Y)
	}
}

func TestNavGrid_DiagonalCornerCuttingPrevented(t *testing.T) {
	// 3x3 grid
	grid := game.NewCustomNavGrid(3, 3, 64, 64)

	// Block (1, 0) and (0, 1)
	grid.SetSolid(1, 0, true)
	grid.SetSolid(0, 1, true)

	// Start at (0, 0), goal at (1, 1).
	// Diagonal move between (1,0) and (0,1) must be blocked because both cardinals are solid!
	start := grid.TileToWorld(0, 0)
	goal := grid.TileToWorld(1, 1)

	path := grid.FindPath(start, goal)
	// (0,0) is trapped by boundaries on top/left, and solid at (1,0) and (0,1).
	// It should NOT squeeze diagonally between the two solid blocks to reach (1,1).
	if len(path) > 0 && path[len(path)-1] == goal {
		t.Fatalf("expected path to not cut through corners of solid blocks")
	}
}
