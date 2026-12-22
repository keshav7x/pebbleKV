package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	fmt.Println("Redis listening on :6379")
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			os.Exit(1)
		}
		
		fmt.Println("Client connected:", conn.RemoteAddr())
		conn.Write([]byte("+PONG\r\n"))
		conn.Close()
	}

}
