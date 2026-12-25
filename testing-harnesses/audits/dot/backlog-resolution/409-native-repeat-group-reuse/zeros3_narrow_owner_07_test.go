package main

// Exact owner test helper declarations extracted from zeros3_b7_test.go.
import (
	"crypto/sha256"
)

func sha256Of(b []byte) [32]byte { return sha256.Sum256(b) }
