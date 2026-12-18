package main

import (
    "fmt"
    "io"
	"crypto/sha256"
    "os"
)

func main() {
    file, err := os.Open("sample.txt")
    if err != nil {
        fmt.Println(err)
        return
    }
    defer file.Close()

    buffer := make([]byte, 4)

     for {
    n, err := io.ReadFull(file, buffer)

    if err != nil &&
        err != io.EOF &&
        err != io.ErrUnexpectedEOF {
        fmt.Println("Read error:", err)
        return
    }

    if n > 0 {
		hash:= sha256.Sum256(buffer[:n])
		fmt.Printf("Chunk: %q", buffer[:n])
		fmt.Printf("size: %d bytes\n", n);
		fmt.Printf("hash: %x\n\n", hash)
        
    }

    if err == io.EOF || err == io.ErrUnexpectedEOF {
        break
    }
}
}