package main

import (
	"os"
	"syscall"
	"testing"
)

func stored74(t testing.TB, path string) int64 {
	t.Helper()
	x, e := os.Stat(path)
	if e != nil {
		t.Fatal(e)
	}
	s, ok := x.Sys().(*syscall.Stat_t)
	if !ok {
		return -1
	}
	return s.Blocks * 512
}
