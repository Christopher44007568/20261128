package scan

import "assetpack/asset"

// detectSceneCycles finds parent-link loops inside one scene graph. Each node
// has at most one parent, so the edges form chains; an iterative walk from
// every node exposes any loop without recursion.
func detectSceneCycles(scene *asset.Asset) [][]string {
	parent := map[string]string{}
	var names []string
	for _, node := range scene.Nodes {
		if node.ParentID != "" {
			parent[node.Name] = node.ParentID
		}
		names = append(names, node.Name)
	}

	seenCycle := map[string]bool{}
	var cycles [][]string
	for _, start := range names {
		visited := map[string]int{}
		var path []string
		cur := start
		for cur != "" {
			if step, ok := visited[cur]; ok {
				loop := append([]string{}, path[step:]...)
				loop = append(loop, cur)
				key := cycleKey(loop)
				if !seenCycle[key] {
					seenCycle[key] = true
					cycles = append(cycles, loop)
				}
				break
			}
			visited[cur] = len(path)
			path = append(path, cur)
			next, ok := parent[cur]
			if !ok {
				break
			}
			cur = next
		}
	}
	return cycles
}

// detectCycles returns one representative cycle per strongly connected
// component that contains an edge, using iterative depth-first search.
// A cycle is reported as the ordered list of node ids along the loop.
func detectCycles(assets []*asset.Asset) [][]string {
	adj := map[string][]string{}
	ids := make([]string, 0, len(assets))
	for _, a := range assets {
		ids = append(ids, a.ID)
		adj[a.ID] = append(adj[a.ID], a.Refs()...)
	}

	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := map[string]int{}
	var stack []string
	onStack := map[string]bool{}
	seenCycle := map[string]bool{}
	var cycles [][]string

	// Iterative DFS with an explicit edge cursor per stack frame.
	for _, start := range ids {
		if color[start] != white {
			continue
		}
		type frame struct {
			id  string
			idx int
		}
		frames := []frame{{id: start}}
		color[start] = gray
		stack = append(stack, start)
		onStack[start] = true

		for len(frames) > 0 {
			f := &frames[len(frames)-1]
			neighbors := adj[f.id]
			if f.idx >= len(neighbors) {
				color[f.id] = black
				onStack[f.id] = false
				if n := len(stack); n > 0 && stack[n-1] == f.id {
					stack = stack[:n-1]
				}
				frames = frames[:len(frames)-1]
				continue
			}
			next := neighbors[f.idx]
			f.idx++
			if color[next] == white {
				color[next] = gray
				stack = append(stack, next)
				onStack[next] = true
				frames = append(frames, frame{id: next})
			} else if onStack[next] {
				cyc := extractCycle(stack, next)
				key := cycleKey(cyc)
				if !seenCycle[key] {
					seenCycle[key] = true
					cycles = append(cycles, cyc)
				}
			}
		}
	}
	return cycles
}

// extractCycle pulls the loop out of the DFS stack: stack[next..end] + next.
func extractCycle(stack []string, next string) []string {
	begin := 0
	for i, id := range stack {
		if id == next {
			begin = i
			break
		}
	}
	loop := append([]string{}, stack[begin:]...)
	loop = append(loop, next)
	return loop
}

// cycleKey canonicalizes a cycle so rotations are not reported twice.
func cycleKey(cyc []string) string {
	if len(cyc) == 0 {
		return ""
	}
	body := cyc
	if cyc[0] == cyc[len(cyc)-1] {
		body = cyc[:len(cyc)-1]
	}
	minIdx := 0
	for i := 1; i < len(body); i++ {
		if body[i] < body[minIdx] {
			minIdx = i
		}
	}
	key := ""
	for i := 0; i < len(body); i++ {
		if i > 0 {
			key += "->"
		}
		key += body[(minIdx+i)%len(body)]
	}
	return key
}
