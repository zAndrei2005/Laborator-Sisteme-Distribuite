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
	primary := 0
	var pendingClient chan int
	pendingWriteVal := 0
	pendingPrimaryAcks := 0
	pendingSyncAcks := 0

	for msg := range chs[id] {
		switch msg.Type {
		case "R1":
			msg.ReplyCh <- x
		case "W1":
			if primary == id {
				x = msg.Value
				msg.ReplyCh <- 0
			} else {
				pendingClient = msg.ReplyCh
				pendingWriteVal = msg.Value
				chs[primary] <- Message{Type: "W2_REQ", From: id}
			}
		case "W2_REQ":
			chs[msg.From] <- Message{Type: "W2_DATA", From: id, Value: x}
		case "W2_DATA":
			x = msg.Value
			primary = id
			x = pendingWriteVal
			if n == 1 {
				pendingClient <- 0
				pendingClient = nil
			} else {
				pendingPrimaryAcks = n - 1
				for i := 0; i < n; i++ {
					if i != id {
						chs[i] <- Message{Type: "NEW_PRIMARY", From: id}
					}
				}
			}
		case "NEW_PRIMARY":
			primary = msg.From
			chs[msg.From] <- Message{Type: "NEW_PRIMARY_ACK", From: id}
		case "NEW_PRIMARY_ACK":
			pendingPrimaryAcks--
			if pendingPrimaryAcks == 0 {
				pendingClient <- 0
				pendingClient = nil
			}
		case "SYNC":
			if primary != id {
				chs[primary] <- msg
			} else {
				if n == 1 {
					msg.ReplyCh <- 0
				} else {
					pendingClient = msg.ReplyCh
					pendingSyncAcks = n - 1
					for i := 0; i < n; i++ {
						if i != id {
							chs[i] <- Message{Type: "W4", From: id, Value: x}
						}
					}
				}
			}
		case "W4":
			x = msg.Value
			chs[msg.From] <- Message{Type: "W5", From: id}
		case "W5":
			pendingSyncAcks--
			if pendingSyncAcks == 0 {
				pendingClient <- 0
				pendingClient = nil
			}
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
		} else if op == "SYNC" {
			reply := make(chan int, 1)
			chs[0] <- Message{Type: "SYNC", ReplyCh: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		close(chs[i])
	}
	wg.Wait()
}