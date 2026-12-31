package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"testing"
)

func TestDuckDBCheckpointReader4962(t *testing.T) {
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
		// A full final-buffer mismatch must itself fail, even without another read.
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
	// The exact full-buffer mismatch must not be hidden by io.ReadFull.
	verified := false
	wrong := bytes.Clone(p)
	wrong[len(wrong)-1] ^= 1
	r := &duckDBCheckpointVerifiedReader{ctx: ctx, r: bytes.NewReader(wrong), h: sha256.New(), remaining: int64(len(wrong)), expected: h, verified: &verified}
	n, e := io.ReadFull(r, make([]byte, len(wrong)))
	if n != 0 || e == nil || e == io.EOF || e == io.ErrUnexpectedEOF || verified {
		t.Fatal("full read hid incomplete proof", n, e, verified)
	}
	n, e = io.ReadFull(r, make([]byte, 1))
	if n != 0 || e == nil {
		t.Fatal("failure not terminal", n, e)
	}
	for _, q := range []struct {
		mode string
		fits bool
		want string
		ok   bool
	}{
		{"", true, "physical", true}, {"auto", true, "physical", true}, {"auto", false, "cdc", true}, {"physical", true, "physical", true}, {"physical", false, "", false}, {"cdc", true, "cdc", true}, {"cdc", false, "cdc", true}, {"unrecognized", true, "", false},
	} {
		v, e := duckDBCheckpointLayout(q.mode, q.fits)
		if (e == nil) != q.ok || v != q.want {
			t.Fatal(q, v, e)
		}
	}
}
