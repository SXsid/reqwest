package internal

import (
	"io"
	"log"
)

func Handler(conn io.ReadWriter) {
	if err := Reader(conn); err != nil {
		log.Println("read error:", err)
		return
	}
	if err := writer(conn); err != nil {
		log.Println("write error:", err)
		return
	}
}
