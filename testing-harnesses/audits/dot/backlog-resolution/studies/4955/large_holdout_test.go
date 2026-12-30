package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"testing"
)

func TestDuckDBCheckpointReader4955(t *testing.T) {
	ctx := context.Background()
	p := []byte("exact source checkpoint bytes")
	h := sha256.Sum256(p)
	for _, v := range []struct {
		body     []byte
		size     int64
		expected [32]byte
		ok       bool
	}{{p, int64(len(p)), h, true}, {p[:len(p)-1], int64(len(p)), h, false}, {append(bytes.Clone(p[:len(p)-1]), 'X'), int64(len(p)), h, false}} {
		verified := false
		r := &duckDBCheckpointVerifiedReader{ctx: ctx, r: bytes.NewReader(v.body), h: sha256.New(), remaining: v.size, expected: v.expected, verified: &verified}
		// io.ReadFull may suppress an error paired with the final full buffer;
		// a normal tree read performs one more call, which must return failure.
		b := make([]byte, 8)
		var e error
		for e == nil {
			_, e = io.ReadFull(r, b)
		}
		if v.ok {
			if !verified || e != io.EOF && e != io.ErrUnexpectedEOF {
				t.Fatal(verified, e)
			}
		} else if verified || e == io.EOF || e == io.ErrUnexpectedEOF {
			t.Fatal("changed/truncated source appeared successful", verified, e)
		}
	}
	for _, q := range []struct {
		mode           string
		prior, current uint64
		want           string
	}{{"", 0, 65536, "physical"}, {"auto", 65536, 65536, "physical"}, {"auto", 65536, 262144, "cdc"}, {"physical", 65536, 262144, "physical"}, {"cdc", 0, 65536, "cdc"}} {
		v, e := duckDBCheckpointLayout(q.mode, q.prior, q.current)
		if e != nil || v != q.want {
			t.Fatal(q, v, e)
		}
	}
}
