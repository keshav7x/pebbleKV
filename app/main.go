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

			fmt.Println("Error accepting connection: ", err.Error())

			os.Exit(1)

		}

		buf := make([]byte, 1024)
		for {

			_, err := conn.Read(buf)

			if err != nil {

				break

			}

			conn.Write([]byte("+PONG\r\n"))

		}

	}

}
