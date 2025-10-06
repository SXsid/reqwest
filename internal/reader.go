package internal

import (
	"fmt"
	"io"
	"log"
)

const MaxSize = 8 << 20

func Reader(conn io.ReadWriter) error {
	buff := make([]byte, MaxSize)
	buffLength := 0
	for {
		n, err := conn.Read(buff[buffLength:])
		if err != nil {
			if err == io.EOF {
				fmt.Println("connection is closed by client")
				return nil
			} else {
				log.Fatal(err)
				return err
			}
		}
		buffLength += n
		// build a parser sep on \r\n
		fmt.Println(string(buff[:n]))
	}
}
