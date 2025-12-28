package main

import (
	"log"
	"net"
)

func main() {
	ln, _ := net.Listen("tcp", ":8080")
	log.Println("listening")

	conn, _ := ln.Accept()
	log.Println("client connected:", conn.RemoteAddr())
}
