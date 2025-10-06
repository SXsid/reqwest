package internal

import "io"

func writer(conn io.ReadWriter) error {
	// Send response back
	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"\r\n" +
		"Request received!"

	_, err := conn.Write([]byte(response))
	if err != nil {
		return err
	}
	return nil
}
