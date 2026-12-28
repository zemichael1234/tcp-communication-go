package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func listentoconnection(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 512)
	for {
		lenn, err := conn.Read(buf)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Printf("\r\033[K%s\nmessage: ", string(buf[:lenn]))

	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: ./client ip:port")
		fmt.Println("example: ./client 80")
		return
	}
	addr := os.Args[1]
	if !strings.Contains(addr, ":") {
		addr += ":80" // default port if none given
	}

	fmt.Println("connecting to", addr, ".......")

	fmt.Println("connecting to server .......")
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("enter your name/handle:")
	var name string
	fmt.Scan(&name)

	_, _ = conn.Write([]byte(name))

	go listentoconnection(conn)
	scanner := bufio.NewScanner(os.Stdin)

	c := 0
	for {
		c++
		if c >= 1 {
			fmt.Printf("message:")
		}
		if scanner.Scan() {
			input := scanner.Text()
			conn.Write([]byte(input))
		}
	}
}
