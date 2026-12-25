package main

// Exact owner test helper declarations extracted from gendata_helpers_test.go.
import (
	"math/rand"
)

func genRandomBytes(seed int64, n int) []byte {
	r := rand.New(rand.NewSource(seed))
	b := make([]byte, n)
	_, _ = r.Read(b)
	return b
}
