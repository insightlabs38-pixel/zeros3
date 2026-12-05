package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"
)

func ma53WantVirtual(t *testing.T, s *Store) map[[32]byte]authVLoc {
	t.Helper()
	known, e := s.authFiles()
	if e != nil {
		t.Fatal(e)
	}
	have := make(map[[32]byte]bool, len(known))
	for _, sha := range known {
		have[sha] = true
	}
	out := make(map[[32]byte]authVLoc)
	e = s.eachLiveManifest(nil, func(lm liveMan) error {
		sha, e := decodeHexSHA256(lm.man.ObjectSHA256)
		if e != nil || !have[sha] {
			return nil
		}
		off := int64(0)
		for _, p := range lm.man.Chunks {
			k, e := decodeHexSHA256(p.SHA256)
			if e != nil {
				return e
			}
			if _, ok := out[k]; !ok {
				out[k] = authVLoc{sha, off, p.Length}
			}
			off += p.Length
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return out
}

func TestMA53VirtualFirstAndRefresh(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			l, m, base := ma53Inventory(t, grouped, 0)
			original := ma53WantVirtual(t, l.s)
			l.s.authVirtualIndex()
			x := bytes.Clone(base)
			off := len(x) * 4 / 5
			r := rand.New(rand.NewSource(532))
			r.Read(x[off:])
			l.put("before-target", x)
			ma53PublishPin(t, l.s, x)
			// Check both overlap plus genuinely new entries after the generation
			// changed. An old map may return an entry correctly but not all of them.
			overlap, newKeys := 0, 0
			other := l.man("before-target")
			keys := map[[32]byte]bool{}
			for _, p := range m.Chunks {
				k, _ := decodeHexSHA256(p.SHA256)
				keys[k] = true
			}
			for _, p := range other.Chunks {
				k, _ := decodeHexSHA256(p.SHA256)
				if keys[k] {
					overlap++
				}
			}
			want := ma53WantVirtual(t, l.s)
			for k, w := range want {
				if _, ok := original[k]; !ok {
					newKeys++
				}
				if g, ok := ma53IndexFind(l.s, k); !ok || g != w {
					t.Fatalf("virtual generation changed first-claim result: %x got=%+v want=%+v", k[:4], g, w)
				}
			}
			if overlap == 0 || newKeys == 0 {
				t.Fatalf("fixture needs genuine shared+new chunks: old=%d new=%d overlap=%d", len(original), newKeys, overlap)
			}
			t.Logf("MA53VIRTUAL grouped=%t entries=%d shared=%d new=%d bytes=%x", grouped, len(want), overlap, newKeys, sha256.Sum256(x))
		})
	}
}

func BenchmarkMA53Virtual(b *testing.B) {
	for _, shape := range []struct {
		name         string
		count, width int
	}{{"tiny", 192, 181}, {"wide", 64, 380000}} {
		b.Run(shape.name, func(b *testing.B) {
			l := newAuthLab(b)
			r := rand.New(rand.NewSource(533))
			for i := 0; i < shape.count; i++ {
				data := make([]byte, shape.width)
				r.Read(data)
				l.put(fmt.Sprintf("path/%08d", i), data)
				ma53PublishPin(b, l.s, data)
			}
			b.ReportAllocs()
			for b.Loop() {
				l.s.auth.vmu.Lock()
				l.s.auth.vidx = nil
				l.s.auth.vmu.Unlock()
				l.s.authVirtualIndex()
			}
		})
	}
}
