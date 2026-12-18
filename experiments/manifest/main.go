
package main

import (
    "fmt"

    "github.com/faheem1251/meshshare/internal/manifest"
)

func main() {
    original, err := manifest.Generate("sample.txt")
    if err != nil {
        fmt.Println(err)
        return
    }

    encoded, err := manifest.Encode(original)
    if err != nil {
        fmt.Println(err)
        return
    }

    fmt.Println(string(encoded))

    recovered, err := manifest.Decode(encoded)
    if err != nil {
        fmt.Println(err)
        return
    }

    fmt.Println("Recovered filename:", recovered.FileName)
    fmt.Println("Recovered size:", recovered.FileSize)

    fmt.Println(
        "File IDs match:",
        original.FileID == recovered.FileID,
    )
}
