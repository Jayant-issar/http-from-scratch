package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func main() {
	listner, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatalf("there was an error while opening tcp listner: %v", err)
	}
	defer listner.Close()

	for {
		fmt.Printf("waiting for a new connection...\n")
		conn, err := listner.Accept()
		if err != nil {
			fmt.Printf("there was an error while accepting tcp conns: %v", err)
			continue
		}

		fmt.Printf("a connection has been accepted from: %v\n", conn.RemoteAddr())
		for line := range getLinesChannel(conn) {
			fmt.Println(line)
		}

	}

}

func getLinesChannel(f io.ReadCloser) <-chan string {
	lines := make(chan string)
	go func() {
		defer f.Close()
		defer close(lines)
		currentLineContents := ""
		for {
			b := make([]byte, 8)
			n, err := f.Read(b)
			if err != nil {
				if currentLineContents != "" {
					lines <- currentLineContents
				}
				if errors.Is(err, io.EOF) {
					break
				}
				fmt.Printf("error: %s\n", err.Error())
				return
			}
			str := string(b[:n])
			parts := strings.Split(str, "\n")
			for i := 0; i < len(parts)-1; i++ {
				lines <- fmt.Sprintf("%s%s", currentLineContents, parts[i])
				currentLineContents = ""
			}
			currentLineContents += parts[len(parts)-1]
		}
	}()
	return lines
}
