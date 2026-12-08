package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type OpType int

const (
	Noop OpType = iota
	Ins
	Del
)

type Op struct {
	Type OpType
	Pos  int
	Ch   rune
	ID   int
}

func IT(a, b Op) Op {
	if a.Type == Noop || b.Type == Noop {
		return a
	}
	switch {
	case a.Type == Ins && b.Type == Ins:
		if b.Pos < a.Pos || (b.Pos == a.Pos && b.ID < a.ID) {
			a.Pos++
		}
	case a.Type == Ins && b.Type == Del:
		if b.Pos < a.Pos {
			a.Pos--
		}
	case a.Type == Del && b.Type == Ins:
		if b.Pos <= a.Pos {
			a.Pos++
		}
	case a.Type == Del && b.Type == Del:
		if b.Pos < a.Pos {
			a.Pos--
		} else if b.Pos == a.Pos {
			return Op{Type: Noop, ID: a.ID}
		}
	}
	return a
}

func apply(doc []rune, op Op) []rune {
	switch op.Type {
	case Ins:
		doc = append(doc, 0)
		copy(doc[op.Pos+1:], doc[op.Pos:])
		doc[op.Pos] = op.Ch
	case Del:
		doc = append(doc[:op.Pos], doc[op.Pos+1:]...)
	}
	return doc
}

type MsgType int

const (
	MsgLocal MsgType = iota
	MsgRemote
	MsgSync
	MsgRead
	MsgSubmit
)

type Message struct {
	Type  MsgType
	Op    Op
	From  int
	Reply chan string
}

func request(ch chan Message, msg Message) string {
	msg.Reply = make(chan string)
	ch <- msg
	return <-msg.Reply
}

type Client struct {
	id     int
	doc    []rune
	buffer []Op
	inbox  chan Message
	server chan Message
}

func (c *Client) receive(s Op) {
	newBuffer := make([]Op, 0, len(c.buffer))
	for _, l := range c.buffer {
		newBuffer = append(newBuffer, IT(l, s))
		s = IT(s, l)
	}
	c.buffer = newBuffer
	c.doc = apply(c.doc, s)
}

func (c *Client) run() {
	for msg := range c.inbox {
		switch msg.Type {
		case MsgLocal:
			c.doc = apply(c.doc, msg.Op)
			c.buffer = append(c.buffer, msg.Op)
			msg.Reply <- ""
		case MsgRemote:
			c.receive(msg.Op)
			msg.Reply <- ""
		case MsgRead:
			msg.Reply <- string(c.doc)
		case MsgSync:
			for _, op := range c.buffer {
				request(c.server, Message{Type: MsgSubmit, Op: op, From: c.id})
			}
			c.buffer = nil
			msg.Reply <- ""
		}
	}
}

func runServer(inbox chan Message, clients []chan Message) {
	var doc []rune
	for msg := range inbox {
		doc = apply(doc, msg.Op)
		for i, ch := range clients {
			if i != msg.From {
				request(ch, Message{Type: MsgRemote, Op: msg.Op})
			}
		}
		msg.Reply <- ""
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	var n, m int
	fmt.Fscan(reader, &n, &m)

	serverCh := make(chan Message)
	clientChs := make([]chan Message, n)
	for i := 0; i < n; i++ {
		clientChs[i] = make(chan Message)
		c := &Client{id: i, inbox: clientChs[i], server: serverCh}
		go c.run()
	}
	go runServer(serverCh, clientChs)

	for done := 0; done < m; {
		line, err := reader.ReadString('\n')
		fields := strings.Fields(line)
		if len(fields) > 0 {
			done++
			switch fields[0] {
			case "INS":
				id, _ := strconv.Atoi(fields[1])
				pos, _ := strconv.Atoi(fields[2])
				ch := []rune(fields[3])[0]
				request(clientChs[id], Message{Type: MsgLocal, Op: Op{Type: Ins, Pos: pos, Ch: ch, ID: id}})
			case "DEL":
				id, _ := strconv.Atoi(fields[1])
				pos, _ := strconv.Atoi(fields[2])
				request(clientChs[id], Message{Type: MsgLocal, Op: Op{Type: Del, Pos: pos, ID: id}})
			case "READ":
				id, _ := strconv.Atoi(fields[1])
				fmt.Fprintf(writer, "\"%s\"\n", request(clientChs[id], Message{Type: MsgRead}))
			case "SYNC":
				for id := 0; id < n; id++ {
					request(clientChs[id], Message{Type: MsgSync})
				}
			}
		}
		if err != nil {
			break
		}
	}
}