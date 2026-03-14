package main

import (
	"fmt"
	"strconv"
	"os"
	"net"
)

func run() error {
	os.WriteFile("test.txt", []byte("hello"), 0644)?

	host, strPort := net.SplitHostPort("localhost:3000")?
	fmt.Println("Host:", host)

	port := strconv.Atoi(strPort)?
	fmt.Println("Port:", port)

	doubled := strconv.Atoi("8080")? * 2
	fmt.Println("Doubled:", doubled)

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Println("Error:", err)
	}
}