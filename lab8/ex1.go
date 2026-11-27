package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

type Message struct {
	Type    string
	From    int
	Value   int
	ReplyCh chan int
}

func node(id int, n int, chs []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	x := 0
	var pendingClient chan int
	pendingAcks := 0
	writeOrigin := -1

	for msg := range chs[id] {
		switch msg.Type {
		case "R1":
			msg.ReplyCh <- x
		case "W1":
			if id == 0 {
				x = msg.Value
				if n == 1 {
					msg.ReplyCh <- 0
				} else {
					pendingClient = msg.ReplyCh
					writeOrigin = 0
					pendingAcks = n - 1
					for i := 1; i < n; i++ {
						chs[i] <- Message{Type: "W3", From: 0, Value: x}
					}
				}
			} else {
				pendingClient = msg.ReplyCh
				chs[0] <- Message{Type: "W2", From: id, Value: msg.Value}
			}
		case "W2":
			x = msg.Value
			writeOrigin = msg.From
			pendingAcks = n - 1
			for i := 1; i < n; i++ {
				chs[i] <- Message{Type: "W3", From: 0, Value: x}
			}
		case "W3":
			x = msg.Value
			chs[0] <- Message{Type: "W4", From: id}
		case "W4":
			pendingAcks--
			if pendingAcks == 0 {
				if writeOrigin == 0 {
					pendingClient <- 0
					pendingClient = nil
				} else {
					chs[writeOrigin] <- Message{Type: "W5", From: 0}
				}
				writeOrigin = -1
			}
		case "W5":
			pendingClient <- 0
			pendingClient = nil
		}
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, m int
	if _, err := fmt.Fscan(in, &n, &m); err != nil {
		return
	}

	chs := make([]chan Message, n)
	for i := 0; i < n; i++ {
		chs[i] = make(chan Message, n+5)
	}

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go node(i, n, chs, &wg)
	}

	for i := 0; i < m; i++ {
		var op string
		fmt.Fscan(in, &op)
		if op == "R" {
			var id int
			fmt.Fscan(in, &id)
			reply := make(chan int, 1)
			chs[id] <- Message{Type: "R1", ReplyCh: reply}
			fmt.Fprintln(out, <-reply)
		} else if op == "W" {
			var id, val int
			fmt.Fscan(in, &id, &val)
			reply := make(chan int, 1)
			chs[id] <- Message{Type: "W1", Value: val, ReplyCh: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		close(chs[i])
	}
	wg.Wait()
}