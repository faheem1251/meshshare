package main

import (
    "crypto/sha256"
    "encoding/binary"
    "fmt"
)

func main() {
    h := sha256.New()

    h.Write([]byte("hello.txt"))

    var buf [4]byte

    binary.BigEndian.PutUint32(buf[:], 258)

    fmt.Printf("Encoded integer: %x\n", buf)

    h.Write(buf[:])

    result := h.Sum(nil)

    fmt.Printf("Hash: %x\n", result)
    fmt.Printf("Hash size: %d bytes\n", len(result))
}