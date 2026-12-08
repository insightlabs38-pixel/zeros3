package main

import (
	"os"
	"testing"
)

// df52PackV2 reports whether the pack file at path is pack format 2; test
// harnesses that build their own packState use it to describe a pack exactly
// as the engine's open does.
func df52PackV2(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return false
	}
	id, err := readPackIndexIdentity(f, st.Size())
	return err == nil && id.v2
}

var _ = testing.Verbose
