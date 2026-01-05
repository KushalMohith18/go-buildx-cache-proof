package main

import (
    "fmt"
    "strings"
    "unicode"
    "golang.org/x/text/unicode/norm"
)

func heavy() string {
    var b strings.Builder
    for i := 0; i < 300000; i++ {
        r := rune(i % unicode.MaxRune)
        b.WriteString(norm.NFC.String(string(r)))
    }
    return b.String()
}

func main() {
    fmt.Println(len(heavy()))
}
