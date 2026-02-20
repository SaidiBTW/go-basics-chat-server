package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}
	go broadcast()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go handleConnection(conn)
	}
}

type client chan<- string

var (
	entering = make(chan client)
	leaving  = make(chan client)
	messages = make(chan string) // all incoming client messages
)

func broadcast() {
	clients := make(map[client]bool)

	for {
		select {
		//Broadcast incoming messages to all clients' outgoing message channels
		case msg := <-messages:
			for cli := range clients {
				cli <- msg
			}

		case cli := <-entering:
			clients[cli] = true
		case cli := <-leaving:
			delete(clients, cli)
			close(cli)
		}
	}
}

func handleConnection(connection net.Conn) {
	ch := make(chan string)         // Outgoing client messages
	go clientWriter(connection, ch) // Start a goroutine to send messages to the client

	who := connection.RemoteAddr().String()
	ch <- "You are " + who
	messages <- who + " has arrived"
	entering <- ch

	input := bufio.NewScanner(connection)
	for input.Scan() {
		messages <- who + ": " + input.Text()
	}

	leaving <- ch
	messages <- who + " has left"
	connection.Close()

}

func clientWriter(connection net.Conn, ch <-chan string) {
	for msg := range ch {
		fmt.Fprintln(connection, msg)
	}
}
