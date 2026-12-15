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
	fmt.Printf("len(queue): %d\n", len(q.q))
	n := q.q[0]
	q.q = q.q[1:]
	return n
}

func (q *queue) String() string {
	return fmt.Sprintf("%v", q.q)
}

type link struct {
	prev    *link
	current *node
}

func (l *link) String() string {
	return fmt.Sprintf("current=[%s] prev=[%s]", l.current, l.prev)
}

func main() {
	edges := pkg.ReadFileIntoStr("cmd/day6/example.txt")
	// fmt.Println(lines[:10])
	// fmt.Printf("len(lines): %d\n", len(lines))

	graph := graph{}
	for _, edge := range edges {
		parseEdge(edge, graph)
	}

	validateMap(graph)

	for id, n := range graph {
		fmt.Printf("%d: %s\n", id, n)
	}
	//
	// fmt.Printf("len(nodes): %d\n", len(nodes))
	corners := findCorners(graph)
	fmt.Printf("coners: %v\n", corners)

	fmt.Printf("start: %d, dest: %d\n", corners[0], corners[1])
	linkedList := shortestPath(graph[corners[0]], graph[corners[1]], graph)
	for i, v := range linkedList {
		fmt.Printf("%d: %s\n", i, v)
	}
	// fmt.Printf("%s\n", walkLinkedList(linkedList))
}

func shortestPath(s, d *node, g graph) []*link {
	visited := map[int]bool{}
	for k := range g {
		visited[k] = false
	}

	linkedList := []*link{}
	queue := &queue{q: []int{}}

	var prev *link = nil

	queue.push(s.id)
	for !queue.isEmpty() {
		n := g[queue.pop()]
		fmt.Printf("visiting node %s\n", n)

		if visited[n.id] {
			continue
		}

		visited[n.id] = true

		if n.id == d.id {
			l := link{current: n, prev: prev}
			linkedList = append(linkedList, &l)
			break
		}

		fmt.Printf("neighbors: %v\n", n.neighbors)
		for _, neighbor := range n.neighbors {
			if visited[neighbor.id] {
				continue
			}

			l := link{current: n, prev: prev}
			linkedList = append(linkedList, &l)
			queue.push(neighbor.id)
			// fmt.Printf("queue: %s\n", queue)
		}

		prev = &link{current: n, prev: prev}

		fmt.Printf("state of the queue: %s\n", queue)
	}

	return linkedList
}

func walkLinkedList(lst []*link, endID int) []int {
	var end *link
	for _, l := range lst {
		if l.current.id == endID {
			end = l
			break
		}
	}

	if end == nil {
		log.Fatal("must have end node")
	}

	path := []int{}
	link := end
	for link.prev != nil {
		link = link.prev
		path = append(path, link.current.id)
	}

	return path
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
		// 6-9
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

	// fmt.Printf("head node: %v\n", nodeMap[nID])

	// add neighbor nodes to the map
	// 861-93,765,996,1430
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

		// fmt.Printf("\tneighbor initialized: %s\n", nodeMap[neighbor.id])
		// fmt.Printf("\thead node neighbor: %v\n", nodeMap[neighbor.id])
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
