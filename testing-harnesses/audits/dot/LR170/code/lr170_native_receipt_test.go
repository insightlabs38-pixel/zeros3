package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test-only token for a modeled trusted producer and explicit encoder profile.
// It is not a proof cache for the real repository and never touches user data.
type receipt170 struct {
	body           string
	scope, profile [32]byte
	count          uint32
	bits           []byte
	mac            [32]byte
}

func mac170(key []byte, r receipt170) (out [32]byte) {
	h := hmac.New(sha256.New, key)
	h.Write([]byte("ZERO-S3/PACK-ENCODER-PROOF/TEST/1"))
	h.Write([]byte(r.body))
	h.Write(r.scope[:])
	h.Write(r.profile[:])
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], r.count)
	h.Write(tmp[:])
	h.Write(r.bits)
	h.Sum(out[:0])
	return out
}
func receiptOK170(key []byte, r receipt170, body string, scope, profile [32]byte, n int) bool {
	if r.body != body || r.scope != scope || r.profile != profile || uint32(n) != r.count || len(r.bits) != (n+7)/8 {
		return false
	}
	want := mac170(key, r)
	return hmac.Equal(r.mac[:], want[:])
}
func TestLR170NativeBoundRepackWitness(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	key := []byte("lr170-synthetic-test-only; never a real secret")
	scope := sha256.Sum256([]byte("one local fixture producer authority"))
	altScope := sha256.Sum256([]byte("another fixture producer authority"))
	profile := sha256.Sum256([]byte("exact pinned codec settings; simulated build identity"))
	altProfile := sha256.Sum256([]byte("different compiler and settings"))
	for _, n := range []int{32, 256, 1024} {
		for shape := 0; shape < 4; shape++ {
			c := newPackCompressor()
			b, e := s.newPackBuilder(tierWarm, c, n)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Abort()
			stamp := receipt170{scope: scope, profile: profile, count: uint32(n), bits: make([]byte, (n+7)/8)}
			for i := range n {
				x := make([]byte, 1024+(i%7)*129)
				for j := range x {
					x[j] = byte((j%37 + i*9) + j/83)
				}
				copy(x, fmt.Sprintf("record %d %d", shape, i))
				out, codec := c.encode(x)
				if codec != packCodecDeflate {
					t.Fatal("fixture", i, codec)
				}
				switch {
				case shape == 3 && i == n-1:
					var diff bool
					out, diff = alternate289(t, x, out)
					if !diff {
						t.Fatal("alternate stream missing")
					}
				case shape == 1 && i%2 == 0, shape == 2:
					// No proof from the producer for this record. Still a valid pack.
				default:
					stamp.bits[i/8] |= 1 << uint(i&7)
				}
				b.addEncoded(sha256.Sum256(x), len(x), out, codec)
			}
			name, _, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, entries, e := statPackFile(name)
			if e != nil || len(entries) != n {
				t.Fatal("layout", e)
			}
			path := filepath.Join(t.TempDir(), info.id+packFileSuffix)
			if e = os.Rename(name, path); e != nil {
				t.Fatal(e)
			}
			stamp.body = info.id
			stamp.mac = mac170(key, stamp)
			witness := stamp
			run := func(mode int) (bool, int) {
				scopeFor, profileFor := scope, profile
				r := witness
				if mode == 2 {
					profileFor = altProfile
				}
				if mode == 3 {
					scopeFor = altScope
				}
				if mode == 4 {
					r.mac[1] ^= 1
				}
				if mode == 5 {
					r.body = "another-physical-body"
				}
				var ordinal, encodes int
				var bound bool
				_, _, e := verifyPackFileGate(path, func(info packInfo, es []packEntry) bool {
					bound = mode != 0 && receiptOK170(key, r, info.id, scopeFor, profileFor, len(es))
					return info.id == stamp.body && len(es) == n
				}, func(e packEntry, data, stored []byte) bool {
					i := ordinal
					ordinal++
					if bound && r.bits[i/8]&(1<<uint(i&7)) != 0 {
						return true
					}
					encodes++
					out, codec := c.encode(data)
					return e.codec == codec && bytes.Equal(out, stored)
				}, nil)
				return e == nil, encodes
			}
			good, old := run(0)
			if good != (shape != 3) || old != n {
				t.Fatal("stock predicate", shape, n, good, old)
			}
			for mode := range 6 {
				ok, num := run(mode)
				expected := n
				if mode == 1 {
					switch shape {
					case 0:
						expected = 0
					case 1:
						expected = (n + 1) / 2
					case 3:
						expected = 1
					}
				}
				if ok != good || num != expected {
					t.Fatal("binding or count", mode, n, shape, ok, num, expected)
				}
			}
			for r := range 6 {
				for q := range 3 {
					arm := (q + r) % 3
					mode := arm
					if arm == 2 {
						mode = 0
					}
					start := time.Now()
					var count int
					for range 5 {
						ok, e := run(mode)
						if ok != good {
							t.Fatal("changed proof", mode, shape, ok)
						}
						count += e
					}
					fmt.Printf("LR170 %d %d %d %d %d %d\n", n, shape, r, arm, count, time.Since(start).Nanoseconds())
				}
			}
		}
	}
}
