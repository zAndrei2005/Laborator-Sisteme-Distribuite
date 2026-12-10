package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

type Kind int

const (
	Gossip Kind = iota
	PushPull
	Read
)

type Message struct {
	Kind  Kind
	Peer  int
	Value float64
	Reply chan float64
}

type Node struct {
	id    int
	value float64
	inbox chan Message
	nodes []chan Message
}

func (nd *Node) run() {
	for msg := range nd.inbox {
		switch msg.Kind {
		case Gossip:
			reply := make(chan float64)
			nd.nodes[msg.Peer] <- Message{Kind: PushPull, Value: nd.value, Reply: reply}
			other := <-reply
			nd.value = (nd.value + other) / 2
			msg.Reply <- nd.value
		case PushPull:
			mine := nd.value
			nd.value = (mine + msg.Value) / 2
			msg.Reply <- mine
		case Read:
			msg.Reply <- nd.value
		}
	}
}

func request(ch chan Message, msg Message) float64 {
	msg.Reply = make(chan float64)
	ch <- msg
	return <-msg.Reply
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var n, k int
	fmt.Fscan(reader, &n, &k)

	values := make([]float64, n)
	for i := range values {
		fmt.Fscan(reader, &values[i])
	}

	adj := make([][]int, n)
	var m int
	if _, err := fmt.Fscan(reader, &m); err == nil {
		for e := 0; e < m; e++ {
			var u, v int
			fmt.Fscan(reader, &u, &v)
			adj[u] = append(adj[u], v)
			adj[v] = append(adj[v], u)
		}
	} else {
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if i != j {
					adj[i] = append(adj[i], j)
				}
			}
		}
	}

	chans := make([]chan Message, n)
	for i := range chans {
		chans[i] = make(chan Message)
	}
	for i := 0; i < n; i++ {
		nd := &Node{id: i, value: values[i], inbox: chans[i], nodes: chans}
		go nd.run()
	}

	for t := 0; t < k; t++ {
		i := rand.Intn(n)
		if len(adj[i]) == 0 {
			continue
		}
		j := adj[i][rand.Intn(len(adj[i]))]
		request(chans[i], Message{Kind: Gossip, Peer: j})
	}

	final := make([]string, n)
	for i := range final {
		final[i] = fmt.Sprintf("%.4f", request(chans[i], Message{Kind: Read}))
	}

	converged := true
	for _, v := range final {
		if v != final[0] {
			converged = false
		}
	}

	if converged {
		fmt.Printf("Toate nodurile au ajuns la valoarea %s\n", final[0])
	} else {
		fmt.Println(strings.Join(final, " "))
	}
}