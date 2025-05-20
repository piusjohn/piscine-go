package main

import "fmt"

func atoi(s string) int {
    var result int
    for i := 0; i < len(s); i++ {
        result = result*10 + int(s[i]-'0')
    }
    return result
}

func main() {
    fmt.Println(atoi("12345"))
}