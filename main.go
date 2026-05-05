package main

import (
	"fmt"
	"net"
	"os"
	"log"
)
func main(){
	l, err := net.Listen("tcp", ":6379")
	if err != nil{
		log.Fatal("cannot listen on port 6379")
	}
	
	defer l.Close()

	conn, err := l.Accept()
	if err != nil{
		fmt.Println(err)
		os.Exit(1)
	}
	defer conn.Close()

	buf := make([]byte, 1024)
	conn.Read(buf)

	fmt.Println(string(buf))

	conn.Write([]byte("+OK/r/n"))
}