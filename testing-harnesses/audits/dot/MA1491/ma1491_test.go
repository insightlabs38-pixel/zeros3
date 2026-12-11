package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"unsafe"
)

func TestMA1491VerifiedSidecars(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, shape := range []string{"plain", "blocked", "native"} {
		objs := map[string][]byte{}
		for i := range 24 {
			size := int(110000 + i*1609)
			name := fmt.Sprintf("record-%03d", i)
			if shape == "plain" || i%5 == 0 {
				objs[name] = genRandomBytes(int64(621+i*3), size)
			} else {
				objs[name] = b5Text(uint64(892+i*7), size)
			}
		}
		var dir string
		if shape == "native" {
			dir = df23Native(t, objs)
		} else {
			dir = t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			b5PutAll(t, s, objs)
			s.sealSegments()
			mustOK(t, s.Close())
			if shape == "blocked" {
				b5Repack(t, dir, repackOptions{BlockLog: 14})
			}
		}
		s, e := OpenStore(dir)
		mustOK(t, e)
		st := s.packSnap()
		entries, total := 0, 0
		for _, pk := range st.packs {
			if pk.open {
				continue
			}
			f, e := os.Open(pk.path)
			mustOK(t, e)
			wire, e := buildRemoteReadIndex(f, pk.size, pk.id, 0)
			mustOK(t, e)
			mustOK(t, f.Close())
			if len(wire) == 0 {
				continue
			}
			// Match the read cache allocation, which allocates exactly the file size.
			cached := make([]byte, len(wire))
			copy(cached, wire)
			wire = cached
			stock, e := parseRemoteReadIndex(wire)
			mustOK(t, e)
			keyed, e := ma1490Parse(wire, true)
			mustOK(t, e)
			offsets, e := ma1490Parse(wire, false)
			mustOK(t, e)
			n := len(stock.entries)
			entries += n
			total += len(wire)
			m := map[byte]int{}
			rng := rand.New(rand.NewPCG(731, 1491))
			indices := rng.Perm(n)
			for _, i := range indices {
				x := stock.entries[i]
				m[x.kind]++
				for _, z := range []*ma1490Index{keyed, offsets} {
					out, ok := z.find(x.off)
					if !ok || out.off != x.off || out.kind != x.kind || !bytes.Equal(out.data, x.data) {
						t.Fatal("verified sidecar lookup differs", shape, i)
					}
				}
			}
			sum := sha256.Sum256(wire)
			t.Logf("MA1491 sidecar shape=%s pack=%d entries=%d raw=%d table=%d dictionary=%d byte_buffer=%d wire=%d stock_rows=%d keyed_rows=%d offset_rows=%d sha=%s",
				shape, pk.size, n, m[remoteReadRaw], m[remoteReadTable], m[remoteReadRecord], cap(wire), len(wire), uintptr(cap(stock.entries))*unsafe.Sizeof(remoteReadEntry{}), uintptr(cap(keyed.rows))*unsafe.Sizeof(ma1490Entry{}), uintptr(cap(offsets.starts))*unsafe.Sizeof(0), hex.EncodeToString(sum[:]))
		}
		if entries == 0 {
			t.Fatal("expected real sidecar entries", shape)
		}
		t.Logf("MA1491 complete shape=%s wire=%d entries=%d", shape, total, entries)
		mustOK(t, s.Close())
	}
}
