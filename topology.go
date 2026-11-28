package icecrack

// blocked reports whether a cell is unavailable ice: an existing crack or a
// cell outside the lake (the bank and grid edge count as permanent obstacles).
func (w *World) blocked(k int) bool {
	if k < 0 {
		return true
	}
	return w.Crack[k] || !w.Lake.Inside[k]
}

// canRemove is the digital-topology "simple point" test for a (4,8) grid.
// Treating crack cells and the lake exterior as obstacles, removing cell k is
// safe exactly when every free (still-walkable) 4-neighbor of k remains mutually
// reachable through the 8-cell ring surrounding k. This single local rule
// forbids graph loops, diagonal "kissing corner" seals and shore-trapped
// pockets alike, so the remaining ice stays one connected collidable surface.
func (w *World) canRemove(k int) bool {
	n := w.N
	x, y := k%n, k/n

	// Ring positions in clockwise order starting at (x-1, y-1).
	ring := [8][2]int{
		{-1, -1}, {0, -1}, {1, -1}, {1, 0},
		{1, 1}, {0, 1}, {-1, 1}, {-1, 0},
	}
	free := [8]bool{}
	free4Neighbors := 0
	for i, d := range ring {
		nk := w.Lake.At(x+d[0], y+d[1])
		isFree := nk >= 0 && w.Lake.Inside[nk] && !w.Crack[nk]
		free[i] = isFree
		if (d[0] == 0 || d[1] == 0) && isFree {
			free4Neighbors++
		}
	}
	if free4Neighbors == 0 {
		// A shore-adjacent cell legitimately terminates a crack at the bank.
		// Interior cracks with no ice neighbor would isolate nothing useful and
		// are still rejected.
		return w.Lake.Shore[k]
	}
	if w.Lake.Shore[k] {
		return w.shoreTerminationSafe(k)
	}

	// All free 4-neighbors must belong to one connected component on the ring,
	// where adjacent ring slots (including diagonal neighbors) are linked.
	// Exterior and cracked cells are obstacles that cannot be traversed.
	seen := [8]bool{}
	start := -1
	for i, f := range free {
		if f && (ring[i][0] == 0 || ring[i][1] == 0) {
			start = i
			break
		}
	}
	stack := []int{start}
	seen[start] = true
	reachable4 := 0
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if ring[i][0] == 0 || ring[i][1] == 0 {
			reachable4++
		}
		for _, nb := range [2]int{(i + 7) % 8, (i + 1) % 8} {
			if free[nb] && !seen[nb] {
				seen[nb] = true
				stack = append(stack, nb)
			}
		}
	}
	return reachable4 == free4Neighbors
}

// shoreTerminationSafe decides whether turning cell k (which touches the bank)
// into a crack traps a pocket of ice. The free 4-neighbors of k are safe to
// separate only if they stay mutually reachable through free ice without passing
// through k. A BFS over the surrounding free ice answers exactly that: a crack
// tip opening onto the broad ice sheet passes, while a crack closing a neck
// against the bank fails.
func (w *World) shoreTerminationSafe(k int) bool {
	n := w.N
	x, y := k%n, k/n
	var freeNeighbors [4]int
	count := 0
	for _, d := range neighbor4 {
		nk := w.Lake.At(x+d.dx, y+d.dy)
		if nk >= 0 && w.Lake.Inside[nk] && !w.Crack[nk] {
			freeNeighbors[count] = nk
			count++
		}
	}
	if count == 0 {
		return true
	}

	seen := make([]bool, n*n)
	stack := []int{freeNeighbors[0]}
	seen[freeNeighbors[0]] = true
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		cx, cy := cur%n, cur/n
		for _, d := range neighbor4 {
			nk := w.Lake.At(cx+d.dx, cy+d.dy)
			if nk < 0 || nk == k || seen[nk] || !w.Lake.Inside[nk] || w.Crack[nk] {
				continue
			}
			seen[nk] = true
			stack = append(stack, nk)
		}
	}
	for i := 0; i < count; i++ {
		if !seen[freeNeighbors[i]] {
			return false
		}
	}
	return true
}
