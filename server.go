package main

import (
	"fmt"
	"log"
	"net"
	"sync"
)

type User struct {
	name string
}

type Message struct {
	conn     net.Conn
	userinfo *User
	message  string
}

var (
	users    = make(map[net.Conn]*User)
	messages = make([]Message, 0, 1024)
	safer    sync.Mutex
)

func (u *User) sendall(mes string) {
	for conns := range users {
		value := fmt.Sprintf("[%v] %s", u.name, mes)
		conns.Write([]byte(value))
	}
}

func (u *User) savetomessage(connection net.Conn, mess string) {
	m := Message{connection, u, mess}
	messages = append(messages, m)
}

func handleConnection(connection net.Conn) {
	defer connection.Close()

	buf := make([]byte, 512)
	name := make([]byte, 10)

	nlen, _ := connection.Read(name)
	usr := &User{
		name: string(name[:nlen]),
	}

	safer.Lock()
	users[connection] = usr

	for i := 0; i < len(messages); i++ {
		val := fmt.Sprintf("[%v] %s\n", messages[i].userinfo.name, messages[i].message)
		connection.Write([]byte(val))
	}
	safer.Unlock()

	for {
		n, err := connection.Read(buf)
		if err != nil {
			fmt.Println(err)
			safer.Lock()
			delete(users, connection)
			usr.savetomessage(connection, "DISCONNECTED")
			usr.sendall("DISCONNECTED")
			safer.Unlock()
			return
		}

		safer.Lock()
		message := string(buf[:n])
		usr.savetomessage(connection, message)
		usr.sendall(message)
		safer.Unlock()
	}
}

func main() {
	ln, err := net.Listen("tcp", ":80")
	if err != nil {
		// handle error
		log.Fatalf(" %v", err)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatalf(" %v", err)
		}
		log.Println("connection from", conn.RemoteAddr())

		go handleConnection(conn)
	}
}
