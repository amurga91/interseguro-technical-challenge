package routing

import (
	"container/heap"
	"fmt"
	"math"
)

// Dijkstra implementa PathFinder con Dijkstra multi-origen: todas las bases
// arrancan a distancia 0 y se explora el grafo una sola vez, respetando el
// sentido de cada arista (base -> siniestro). Complejidad O((V+E) log V).
type Dijkstra struct{}

func NewDijkstra() *Dijkstra { return &Dijkstra{} }

type item struct {
	node   string
	dist   float64
	origin int // índice de la base de origen; desempata de forma determinista
}

type minHeap []item

func (h minHeap) Len() int { return len(h) }
func (h minHeap) Less(i, j int) bool {
	if h[i].dist != h[j].dist {
		return h[i].dist < h[j].dist
	}
	return h[i].origin < h[j].origin
}
func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)   { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

// NearestDepot devuelve la ruta más corta desde la base más cercana hasta target.
// En empate de distancia gana la base que aparece primero en depots.
func (Dijkstra) NearestDepot(g Graph, depots []string, target string) (Result, error) {
	if len(depots) == 0 {
		return Result{}, ErrNoDepots
	}
	if err := g.Validate(); err != nil {
		return Result{}, err
	}
	nodes := g.nodes()
	if _, ok := nodes[target]; !ok {
		return Result{}, fmt.Errorf("%w: %q", ErrUnknownLocation, target)
	}

	dist := make(map[string]float64, len(nodes))
	origin := make(map[string]int, len(nodes))
	prev := make(map[string]string, len(nodes))
	for n := range nodes {
		dist[n] = math.Inf(1)
	}

	h := &minHeap{}
	for i, d := range depots {
		if _, ok := nodes[d]; !ok {
			return Result{}, fmt.Errorf("%w: base %q", ErrUnknownLocation, d)
		}
		if dist[d] == 0 { // base repetida
			continue
		}
		dist[d], origin[d] = 0, i
		heap.Push(h, item{node: d, dist: 0, origin: i})
	}

	for h.Len() > 0 {
		cur := heap.Pop(h).(item)
		if cur.dist > dist[cur.node] || (cur.dist == dist[cur.node] && cur.origin > origin[cur.node]) {
			continue // entrada obsoleta
		}
		if cur.node == target {
			break
		}
		for next, w := range g[cur.node] {
			nd := cur.dist + w
			if nd < dist[next] || (nd == dist[next] && cur.origin < origin[next]) {
				dist[next], origin[next], prev[next] = nd, cur.origin, cur.node
				heap.Push(h, item{node: next, dist: nd, origin: cur.origin})
			}
		}
	}

	if math.IsInf(dist[target], 1) {
		return Result{}, ErrUnreachable
	}

	path := []string{target}
	for n := target; ; {
		p, ok := prev[n]
		if !ok {
			break
		}
		path = append(path, p)
		n = p
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return Result{
		FromDepot: depots[origin[target]],
		To:        target,
		Path:      path,
		Distance:  dist[target],
	}, nil
}
