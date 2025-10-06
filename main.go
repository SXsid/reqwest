package main

import (
	"fmt"
	"log"
	"net"

	"github.com/SXsid/reqwest/internal"
)

func main() {
	con, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatalf("error occured while assing port", err.Error)
	}
	for {
		user, err := con.Accept()
		if err != nil {
			fmt.Printf("erroc while makeing tcp connect with clinet")
		}
		fmt.Println("connection came", user)
		go func(conn net.Conn) {
			defer conn.Close()
			internal.Handler(conn)
		}(user)
	}
}
