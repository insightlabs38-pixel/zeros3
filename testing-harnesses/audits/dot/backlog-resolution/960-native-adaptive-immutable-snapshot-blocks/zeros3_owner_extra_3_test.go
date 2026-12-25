package main

import "crypto/sha256"

// Exact owner helper 6e88dfbfdd7d072cdbbd573839d87b340ff4898a
func sha256Sum(b []byte) [32]byte { return sha256.Sum256(b) }
