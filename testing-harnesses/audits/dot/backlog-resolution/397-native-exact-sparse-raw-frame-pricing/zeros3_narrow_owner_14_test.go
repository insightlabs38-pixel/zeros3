package main

// Exact owner test helper declarations extracted from zeros3_df42_test.go.
import (
	"crypto/sha256"
)

func sha256Sum(b []byte) [32]byte { return sha256.Sum256(b) }
