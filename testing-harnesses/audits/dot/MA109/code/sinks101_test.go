package main

import (
	"crypto/sha256"
	"fmt"
)

var ma100Out []byte

func ma100IDs(n, shared int) []repIXIdentity {
	a := make([]repIXIdentity, n)
	for i := range a {
		a[i] = sha256.Sum256([]byte(fmt.Sprint(i)))
		clear(a[i][:shared])
	}
	return a
}
