package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"testing"
)

func TestMA273KnownProofAndExpectedDigestGuards(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	raw := bytes.Repeat([]byte("held"), 2017)
	want := sha256.Sum256(raw)
	if _, e = s.casWrite(raw); e != nil {
		t.Fatal(e)
	}
	for _, known := range []bool{false, true} {
		opt := ingestOptions{size: 1, expected: &xdBaseRef{Size: int64(len(raw)), SHA: want}}
		if known {
			opt.known = func(off, n int64) ([32]byte, bool) {
				if off != 0 || n != int64(len(raw)) {
					t.Fatal(off, n)
				}
				return want, true
			}
		}
		got, e := s.ingestStream(bytes.NewReader(raw), false, opt)
		if e != nil || got.objSHA256 != want || len(got.chunks) != 1 || got.chunks[0].SHA256 != fmt.Sprintf("%x", want) {
			t.Fatal(known, e)
		}
		opt.expected.SHA = [32]byte{1}
		_, e = s.ingestStream(bytes.NewReader(raw), false, opt)
		if !errors.Is(e, errAuthMismatch) {
			t.Fatal(known, e)
		}
	}
}
