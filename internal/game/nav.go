package game

import (
	"container/heap"
	"math"
)

// NavGrid represents a 2D navigation grid over a level.
type NavGrid struct {
	WidthInTiles  int
	HeightInTiles int
	TileWidth     int
	TileHeight    int
	solid         []bool
}

// NewNavGrid creates a NavGrid from a Level, marking tiles that have collision as solid.
func NewNavGrid(level *Level) *NavGrid {
	if level == nil {
		return nil
	}
	grid := &NavGrid{
		WidthInTiles:  level.WidthInTiles,
		HeightInTiles: level.HeightInTiles,
		TileWidth:     level.TileWidth,
		TileHeight:    level.TileHeight,
		solid:         make([]bool, level.WidthInTiles*level.HeightInTiles),
	}

	for _, tile := range level.Tiles {
		if tile.Ref != nil && len(tile.Ref.Collision) > 0 {
			tx := int(math.Floor(tile.X / float64(level.TileWidth)))
			ty := int(math.Floor(tile.Y / float64(level.TileHeight)))
			if grid.InBounds(tx, ty) {
				grid.SetSolid(tx, ty, true)
			}
		}
	}

	return grid
}

// NewCustomNavGrid creates a blank NavGrid with specified dimensions.
func NewCustomNavGrid(widthInTiles, heightInTiles, tileWidth, tileHeight int) *NavGrid {
	return &NavGrid{
		WidthInTiles:  widthInTiles,
		HeightInTiles: heightInTiles,
		TileWidth:     tileWidth,
		TileHeight:    tileHeight,
		solid:         make([]bool, widthInTiles*heightInTiles),
	}
}

// InBounds returns true if the tile coordinates are within the grid bounds.
func (g *NavGrid) InBounds(tx, ty int) bool {
	return tx >= 0 && tx < g.WidthInTiles && ty >= 0 && ty < g.HeightInTiles
}

// IsSolid returns true if (tx, ty) is out of bounds or marked solid.
func (g *NavGrid) IsSolid(tx, ty int) bool {
	if !g.InBounds(tx, ty) {
		return true
	}
	return g.solid[ty*g.WidthInTiles+tx]
}

// SetSolid marks tile (tx, ty) as solid or walkable.
func (g *NavGrid) SetSolid(tx, ty int, solid bool) {
	if g.InBounds(tx, ty) {
		g.solid[ty*g.WidthInTiles+tx] = solid
	}
}

// WorldToTile converts world coordinates to tile grid coordinates.
func (g *NavGrid) WorldToTile(p Vector2) (int, int) {
	tx := int(math.Floor(p.X / float64(g.TileWidth)))
	ty := int(math.Floor(p.Y / float64(g.TileHeight)))
	return tx, ty
}

// TileToWorld converts tile coordinates to the center of the tile in world space.
func (g *NavGrid) TileToWorld(tx, ty int) Vector2 {
	return Vector2{
		X: float64(tx*g.TileWidth) + float64(g.TileWidth)/2.0,
		Y: float64(ty*g.TileHeight) + float64(g.TileHeight)/2.0,
	}
}

// HasLineOfSight checks whether a direct path of given radius/clearance can be traversed
// between from and to without intersecting any solid tiles.
func (g *NavGrid) HasLineOfSight(from, to Vector2, clearance float64) bool {
	if g == nil {
		return true
	}

	dx := to.X - from.X
	dy := to.Y - from.Y
	dist := math.Hypot(dx, dy)

	if clearance <= 0 {
		clearance = 1.0
	}

	stepSize := clearance / 2.0
	if stepSize < 4.0 {
		stepSize = 4.0
	}
	maxStep := float64(g.TileWidth) / 2.0
	if stepSize > maxStep && maxStep > 0 {
		stepSize = maxStep
	}

	steps := int(math.Ceil(dist / stepSize))
	if steps < 1 {
		steps = 1
	}

	clrSq := clearance * clearance
	tw := float64(g.TileWidth)
	th := float64(g.TileHeight)

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		px := from.X + t*dx
		py := from.Y + t*dy

		minTx := int(math.Floor((px - clearance) / tw))
		maxTx := int(math.Floor((px + clearance) / tw))
		minTy := int(math.Floor((py - clearance) / th))
		maxTy := int(math.Floor((py + clearance) / th))

		for tx := minTx; tx <= maxTx; tx++ {
			for ty := minTy; ty <= maxTy; ty++ {
				if g.IsSolid(tx, ty) {
					// Closest point on tile AABB [tx*tw, (tx+1)*tw] x [ty*th, (ty+1)*th]
					nearestX := math.Max(float64(tx)*tw, math.Min(px, float64(tx+1)*tw))
					nearestY := math.Max(float64(ty)*th, math.Min(py, float64(ty+1)*th))
					d2 := (px-nearestX)*(px-nearestX) + (py-nearestY)*(py-nearestY)
					if d2 < clrSq {
						return false
					}
				}
			}
		}
	}

	return true
}

func (g *NavGrid) findNearestWalkable(tx, ty int) (int, int, bool) {
	if !g.IsSolid(tx, ty) {
		return tx, ty, true
	}
	for radius := 1; radius <= 5; radius++ {
		for dy := -radius; dy <= radius; dy++ {
			for dx := -radius; dx <= radius; dx++ {
				if int(math.Abs(float64(dx))) != radius && int(math.Abs(float64(dy))) != radius {
					continue
				}
				nx, ny := tx+dx, ty+dy
				if g.InBounds(nx, ny) && !g.IsSolid(nx, ny) {
					return nx, ny, true
				}
			}
		}
	}
	return tx, ty, false
}

type astarNode struct {
	x, y   int
	gScore float64
	fScore float64
	index  int
}

type priorityQueue []*astarNode

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].fScore < pq[j].fScore }
func (pq priorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}
func (pq *priorityQueue) Push(x any) {
	n := len(*pq)
	node := x.(*astarNode)
	node.index = n
	*pq = append(*pq, node)
}
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	node := old[n-1]
	old[n-1] = nil
	node.index = -1
	*pq = old[0 : n-1]
	return node
}

func octileDistance(x1, y1, x2, y2 int) float64 {
	dx := math.Abs(float64(x1 - x2))
	dy := math.Abs(float64(y1 - y2))
	return math.Max(dx, dy) + (math.Sqrt2-1.0)*math.Min(dx, dy)
}

// FindPath computes a smoothed path of world waypoints from start to target using A*.
func (g *NavGrid) FindPath(from, to Vector2) []Vector2 {
	if g == nil {
		return []Vector2{to}
	}

	startTx, startTy := g.WorldToTile(from)
	goalTx, goalTy := g.WorldToTile(to)

	// If start or goal is solid, find the nearest walkable cell
	startTx, startTy, okStart := g.findNearestWalkable(startTx, startTy)
	goalTx, goalTy, okGoal := g.findNearestWalkable(goalTx, goalTy)
	if !okStart || !okGoal {
		return nil
	}

	// Check if already in the same tile and line of sight is clear
	const clearance = 16.0
	if startTx == goalTx && startTy == goalTy {
		if g.HasLineOfSight(from, to, clearance) {
			return []Vector2{to}
		}
	}

	// If unobstructed line of sight exists directly to goal, take it
	if g.HasLineOfSight(from, to, clearance) {
		return []Vector2{to}
	}

	startIndex := startTy*g.WidthInTiles + startTx
	goalIndex := goalTy*g.WidthInTiles + goalTx

	gScore := make(map[int]float64)
	gScore[startIndex] = 0

	cameFrom := make(map[int]int)

	openPQ := make(priorityQueue, 0)
	openMap := make(map[int]*astarNode)

	startH := octileDistance(startTx, startTy, goalTx, goalTy)
	startNode := &astarNode{
		x:      startTx,
		y:      startTy,
		gScore: 0,
		fScore: startH,
	}
	heap.Push(&openPQ, startNode)
	openMap[startIndex] = startNode

	closed := make(map[int]bool)

	closestIndex := startIndex
	closestH := startH

	type neighbor struct {
		dx, dy int
		cost   float64
	}
	neighbors := []neighbor{
		// Cardinals
		{1, 0, 1.0}, {-1, 0, 1.0}, {0, 1, 1.0}, {0, -1, 1.0},
		// Diagonals
		{1, 1, math.Sqrt2}, {-1, 1, math.Sqrt2}, {1, -1, math.Sqrt2}, {-1, -1, math.Sqrt2},
	}

	foundGoal := false

	for openPQ.Len() > 0 {
		curr := heap.Pop(&openPQ).(*astarNode)
		currIndex := curr.y*g.WidthInTiles + curr.x
		delete(openMap, currIndex)
		closed[currIndex] = true

		if currIndex == goalIndex {
			foundGoal = true
			break
		}

		h := octileDistance(curr.x, curr.y, goalTx, goalTy)
		if h < closestH {
			closestH = h
			closestIndex = currIndex
		}

		for _, nb := range neighbors {
			nx := curr.x + nb.dx
			ny := curr.y + nb.dy

			if !g.InBounds(nx, ny) || g.IsSolid(nx, ny) {
				continue
			}

			// Diagonal movement requires both adjacent cardinal tiles to be walkable (prevent corner cutting)
			if nb.dx != 0 && nb.dy != 0 {
				if g.IsSolid(curr.x+nb.dx, curr.y) || g.IsSolid(curr.x, curr.y+nb.dy) {
					continue
				}
			}

			nIndex := ny*g.WidthInTiles + nx
			if closed[nIndex] {
				continue
			}

			tentativeG := curr.gScore + nb.cost
			currentG, exists := gScore[nIndex]
			if !exists || tentativeG < currentG {
				cameFrom[nIndex] = currIndex
				gScore[nIndex] = tentativeG
				f := tentativeG + octileDistance(nx, ny, goalTx, goalTy)

				if existingNode, inOpen := openMap[nIndex]; inOpen {
					existingNode.gScore = tentativeG
					existingNode.fScore = f
					heap.Fix(&openPQ, existingNode.index)
				} else {
					node := &astarNode{
						x:      nx,
						y:      ny,
						gScore: tentativeG,
						fScore: f,
					}
					heap.Push(&openPQ, node)
					openMap[nIndex] = node
				}
			}
		}
	}

	endIndex := goalIndex
	if !foundGoal {
		endIndex = closestIndex
		if endIndex == startIndex {
			return nil
		}
	}

	// Reconstruct raw tile path
	tilePath := make([]Vector2, 0)
	curr := endIndex
	for curr != startIndex {
		cy := curr / g.WidthInTiles
		cx := curr % g.WidthInTiles
		tilePath = append(tilePath, g.TileToWorld(cx, cy))
		curr = cameFrom[curr]
	}

	// Reverse path
	for i, j := 0, len(tilePath)-1; i < j; i, j = i+1, j-1 {
		tilePath[i], tilePath[j] = tilePath[j], tilePath[i]
	}

	// Build raw world path starting from `from`, through tile centers, to `to`
	rawPath := make([]Vector2, 0, len(tilePath)+2)
	rawPath = append(rawPath, from)
	rawPath = append(rawPath, tilePath...)
	if foundGoal {
		rawPath = append(rawPath, to)
	}

	return g.SmoothPath(rawPath, clearance)
}

// SmoothPath simplifies a path by shortcutting waypoints that have an unobstructed line of sight.
func (g *NavGrid) SmoothPath(path []Vector2, clearance float64) []Vector2 {
	if len(path) <= 2 {
		return path
	}

	smoothed := make([]Vector2, 0, len(path))
	smoothed = append(smoothed, path[0])

	current := 0
	for current < len(path)-1 {
		furthest := current + 1
		for candidate := len(path) - 1; candidate > current+1; candidate-- {
			if g.HasLineOfSight(path[current], path[candidate], clearance) {
				furthest = candidate
				break
			}
		}
		smoothed = append(smoothed, path[furthest])
		current = furthest
	}

	// If the smoothed path has the start position as first waypoint, drop it so the agent moves to the next
	if len(smoothed) > 1 && smoothed[0] == path[0] {
		smoothed = smoothed[1:]
	}

	return smoothed
}
