package main

import (
	"fmt"
	"strings"
)

func main() {
	pattern := "abba"
	s := "dog dog dog dog"
	fmt.Println(wordPattern(pattern, s))
}

func wordPattern(pattern string, s string) bool {
    m := make(map[rune]string, len([]rune(pattern)))
    w := strings.Split(s, " ")
    ctrl := make(map[string]struct{}, len(w))

    if len([]rune(pattern)) != len(w) {
        return false
    }

    for idx, p := range []rune(pattern) {
        word, ok := m[p]
        if !ok {
            _, ok := ctrl[w[idx]]
            if !ok {
                m[p] = w[idx]
            } else {
                return false
            }
        } else {
            if word != w[idx] {
                return false
            } 
        }
    }
    return true
}