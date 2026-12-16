package main

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"aoc2026/pkg"
)

type node struct {
	id        int
	neighbors []*node
	isCorner  bool
}

type graph = map[int]*node

func (n *node) String() string {
	ns := []int{}
	for _, n := range n.neighbors {
		ns = append(ns, n.id)
	}
	return fmt.Sprintf("ID=%d neighbors=%v, isCorner=%v\n", n.id, ns, n.isCorner)
}

type queue struct {
	g graph
	q []int
}

func (q *queue) isEmpty() bool {
	return len(q.q) == 0
}

func (q *queue) push(v int) {
	q.q = append(q.q, v)
}

func (q *queue) pop() int {
	// fmt.Printf("len(queue): %d\n", len(q.q))
	n := q.q[0]
	q.q = q.q[1:]
	return n
}

func (q *queue) String() string {
	return fmt.Sprintf("%v", q.q)
}

func main() {
	edges := pkg.ReadFileIntoStr("cmd/day6/input.txt")

	graph := graph{}
	for _, edge := range edges {
		parseEdge(edge, graph)
	}

	validateMap(graph)

	corners := findCorners(graph)
	fmt.Printf("corners: %v\n", corners)

	type corner struct {
		id           int
		diagID       int
		adjIDs       []int
		diagonalDist int
	}

	c := &corner{id: corners[0]}
	dists := map[int]int{}
	start := graph[corners[0]]

	var diagID, maxDist int
	for i := 1; i < len(corners); i++ {
		id := corners[i]
		dest := graph[id]
		dist := shortestPath(start, dest, graph)
		dists[id] = dist[dest.id]

		if dists[id] > maxDist {
			maxDist = dists[id]
			diagID = id
		}
	}

	c.diagID = diagID
	c.adjIDs = []int{}
	c.diagonalDist = maxDist
	for id := range dists {
		if id != c.diagID {
			c.adjIDs = append(c.adjIDs, id)
		}
	}

	dist1 := shortestPath(graph[c.id], graph[c.diagID], graph)
	dist2 := shortestPath(graph[c.adjIDs[0]], graph[c.adjIDs[1]], graph)

	center := []int{}
	for id, d := range dist2 {
		if d < 0 {
			continue
		}
		if d == c.diagonalDist/2 && dist1[id] == c.diagonalDist/2 && !slices.Contains(center, id) {
			center = append(center, id)
		}
	}

	if len(center) != 1 {
		log.Fatalf("expected one center, got %v\n", center)
	}
	fmt.Printf("center: %v\n", center)
}

func shortestPath(s, d *node, g graph) map[int]int {
	visited := map[int]bool{}
	dist := map[int]int{}
	for k := range g {
		visited[k] = false
		dist[k] = -1
	}

	queue := &queue{q: []int{}}

	queue.push(s.id)
	dist[s.id] = 0

	for !queue.isEmpty() {
		n := g[queue.pop()]

		if visited[n.id] {
			continue
		}

		visited[n.id] = true

		if n.id == d.id {
			break
		}

		for _, neighbor := range n.neighbors {
			if visited[neighbor.id] {
				continue
			}

			dist[neighbor.id] = dist[n.id] + 1
			queue.push(neighbor.id)
		}
	}

	return dist
}

func findCorners(graph graph) []int {
	corners := []int{}
	for id, node := range graph {
		if len(node.neighbors) == 2 {
			corners = append(corners, id)
		}
	}

	if len(corners) != 4 {
		log.Fatalf("expected 4 corners, got %d: %v\n", len(corners), corners)
	}
	return corners
}

func validateMap(m map[int]*node) {
	for _, node := range m {
		if len(node.neighbors) > 4 || len(node.neighbors) == 0 {
			log.Fatalf("wrong parsing for node: %v\n", node)
		}

		for _, neighbor := range node.neighbors {
			if _, exist := m[neighbor.id]; !exist {
				log.Fatalf("expected neighbor %d for head node %d to be in map but it's not\n", neighbor.id, node.id)
			}
		}
	}
}

func parseEdge(edge string, nodeMap map[int]*node) {
	var nID int

	for _, item := range strings.Split(edge, ",") {
		if strings.Contains(item, "-") {
			spl := strings.Split(item, "-")
			if len(spl) != 2 {
				log.Fatalf("expected two ints of pattern <int1>-<int2>, got %s\n", item)
			}

			nID = toInt(spl[0])
			n, exist := nodeMap[nID]
			if !exist {
				nodeMap[nID] = initNode(spl[0])
				n = nodeMap[nID]
			}

			n.neighbors = append(n.neighbors, initNode(spl[1]))
			nodeMap[n.id] = n
			nID = n.id

		} else {
			nodeMap[nID].neighbors = append(nodeMap[nID].neighbors, initNode(item))
		}
	}

	for _, neighbor := range nodeMap[nID].neighbors {
		if _, exist := nodeMap[neighbor.id]; !exist {
			nodeMap[neighbor.id] = neighbor
		}

		ids := []int{}
		for _, nneighbor := range nodeMap[neighbor.id].neighbors {
			ids = append(ids, nneighbor.id)
		}

		if !slices.Contains(ids, nID) {
			nodeMap[neighbor.id].neighbors = append(nodeMap[neighbor.id].neighbors, nodeMap[nID])
		}
	}
}

func initNode(id string) *node {
	n := node{id: toInt(id), neighbors: []*node{}}
	return &n
}

func toInt(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("failed to convert %s to int\n", s)
	}
	return int(v)
}
