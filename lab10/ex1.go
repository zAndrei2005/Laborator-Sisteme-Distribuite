package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

const (
	S = iota
	I
)

type Message struct {
	From int
}

type Command int

const (
	CmdSend Command = iota
	CmdUpdate
)

type Node struct {
	id        int
	state     int
	neighbors []int
	inbox     chan Message
	control   chan Command
	report    chan int
	peers     []chan Message
}

func (nd *Node) run() {
	for cmd := range nd.control {
		switch cmd {
		case CmdSend:
			sent := 0
			if nd.state == I && len(nd.neighbors) > 0 {
				j := nd.neighbors[rand.Intn(len(nd.neighbors))]
				nd.peers[j] <- Message{From: nd.id}
				sent = 1
			}
			nd.report <- sent
		case CmdUpdate:
			received := false
			for done := false; !done; {
				select {
				case <-nd.inbox:
					received = true
				default:
					done = true
				}
			}
			if received {
				nd.state = I
			}
			nd.report <- nd.state
		}
	}
}

func reachable(adj [][]int, s int) int {
	seen := make([]bool, len(adj))
	seen[s] = true
	queue := []int{s}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range adj[u] {
			if !seen[v] {
				seen[v] = true
				queue = append(queue, v)
			}
		}
	}
	count := 0
	for _, ok := range seen {
		if ok {
			count++
		}
	}
	return count
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var n, m, s int
	fmt.Fscan(reader, &n, &m, &s)

	adj := make([][]int, n)
	for e := 0; e < m; e++ {
		var u, v int
		fmt.Fscan(reader, &u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	if reachable(adj, s) < n {
		fmt.Println(-1)
		return
	}

	inboxes := make([]chan Message, n)
	for i := range inboxes {
		inboxes[i] = make(chan Message, n)
	}
	report := make(chan int, n)
	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{
			id:        i,
			state:     S,
			neighbors: adj[i],
			inbox:     inboxes[i],
			control:   make(chan Command),
			report:    report,
			peers:     inboxes,
		}
		if i == s {
			nodes[i].state = I
		}
		go nodes[i].run()
	}

	infected, rounds, messages := 1, 0, 0
	for infected < n {
		rounds++
		for _, nd := range nodes {
			nd.control <- CmdSend
		}
		for range nodes {
			messages += <-report
		}
		for _, nd := range nodes {
			nd.control <- CmdUpdate
		}
		infected = 0
		for range nodes {
			if <-report == I {
				infected++
			}
		}
	}

	fmt.Println(rounds)
	fmt.Println(messages)
}