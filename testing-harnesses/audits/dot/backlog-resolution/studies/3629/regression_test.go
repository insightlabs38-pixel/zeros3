package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeLR44Compact3629(t *testing.T) {
	base := "/workspace/scratch/59970b1bf780"
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := filepath.Join(base, "zs-dot.xdz0Ui/toolchain/go/src")
	paths, e := filepath.Glob(filepath.Join(root, "cmd/compile/internal/ssa/*.go"))
	must(e)
	var source []byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		source = append(source, b...)
		if len(source) >= 1<<20 {
			break
		}
	}
	if len(source) < 1<<20 {
		t.Fatal("actual source size", len(source))
	}
	source = source[:1<<20]
	elf, e := os.ReadFile(filepath.Join(base, "zs-bcj-cross3618/gofmt-arm64-a"))
	must(e)
	elf = elf[:1<<20]
	old, e := os.ReadFile(filepath.Join(base, "zs-go126-3572/go/src/net/http/server.go"))
	must(e)
	newer, e := os.ReadFile(filepath.Join(root, "net/http/server.go"))
	must(e)
	gz := func(raw []byte, stride int) []byte {
		var buf bytes.Buffer
		w, e := gzip.NewWriterLevel(&buf, 6)
		must(e)
		w.Name = "current-LR44-actual"
		for i := 0; i < len(raw); i += stride {
			_, e = w.Write(raw[i:min(i+stride, len(raw))])
			must(e)
			if i+stride < len(raw) {
				must(w.Flush())
			}
		}
		must(w.Close())
		return buf.Bytes()
	}
	type profile struct {
		Name         string
		Base, Target []byte
		Stride       int
		Mode         string
	}
	var profiles []profile
	for _, p := range []struct {
		name string
		raw  []byte
	}{{"source", source}, {"elf", elf}} {
		for _, stride := range []int{16384, 4096, 1024, 768} {
			profiles = append(profiles, profile{p.name, p.raw, p.raw, stride, "exact"})
		}
	}
	for _, mode := range []string{"exact", "relative"} {
		profiles = append(profiles, profile{"changed-http", old, newer, 4096, mode})
	}
	for _, p := range profiles {
		t.Run(fmt.Sprintf("%s-%d-%s", p.Name, p.Stride, p.Mode), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			base, target := gz(p.Base, p.Stride), gz(p.Target, p.Stride)
			store := map[[32]byte][]byte{}
			add := func(b []byte) [32]byte { id := sha256.Sum256(b); store[id] = bytes.Clone(b); return id }
			var parts []repMember
			for off := 0; off < len(base); off += 32768 {
				b := base[off:min(len(base), off+32768)]
				parts = append(parts, repMember{Role: repStored, SHA: add(b), Size: int64(len(b))})
			}
			var observed *deflateTranslatePlan
			var legacyBytes, legacyPlain int
			var memberCount int
			var closure []repMember
			l44ObserveTranslation = func(i translateIndex, m []repMember, off int, mode byte, w, j int) {
				observed = &deflateTranslatePlan{index: i, baseOffset: off, mode: mode, corrected: mode == 1}
				legacyBytes, legacyPlain, memberCount = w, j, len(m)
				closure = append([]repMember(nil), m...)
			}
			defer func() { l44ObserveTranslation = nil }()
			wire, _, _, legacyErr := compileDeflateTranslation(context.Background(), base, target, p.Mode, parts, add)
			if observed == nil {
				t.Logf("native compiler refused before recipe: %v", legacyErr)
				return
			}
			packed, plain, e := l44Encode(observed, "packed", true)
			must(e)
			alt, e := l44Decode(packed)
			if len(packed) > repDirectMax || len(plain) > 4<<20 {
				if e == nil {
					t.Fatal("compact cap not enforced")
				}
				t.Logf("held actual packed cap target=%d legacy=%d expanded=%d compact=%d expanded=%d frames=%d members=%d", len(target), legacyBytes, legacyPlain, len(packed), len(plain), len(observed.index.Frames), memberCount)
				return
			}
			must(e)
			record := repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: closure, Recipe: packed}
			body, e := record.marshal()
			must(e)
			if len(body) <= repDirectMax {
				recovered, e := unmarshalRep(body, repProdLimits)
				must(e)
				if !bytes.Equal(recovered.Recipe, packed) {
					t.Fatal("actual representation receipt")
				}
				l44NativePack3629(t, target, closure, body, store, packed, wire, legacyErr)

			}
			t.Logf("actual complete representation %d direct=%v (metadata wire=%d)", len(body), len(body) <= repDirectMax, len(packed))
			fetch := func(id [32]byte) ([]byte, error) {
				b, ok := store[id]
				if !ok || sha256.Sum256(b) != id {
					return nil, fmt.Errorf("missing member")
				}
				return b, nil
			}
			out, _, e := alt.read(0, len(target), len(packed), fetch)
			must(e)
			if !bytes.Equal(out, target) {
				t.Fatal("compact whole mismatch")
			}
			for _, off := range []int{0, len(target) / 3, len(target) / 2, max(0, len(target)-128)} {
				n := min(128, len(target)-off)
				b, _, e := alt.read(off, n, len(packed), fetch)
				must(e)
				if !bytes.Equal(b, target[off:off+n]) {
					t.Fatal("compact selected")
				}
			}
			if legacyErr == nil {
				stock, e := parseDeflateTranslate(wire)
				must(e)
				if !reflect.DeepEqual(stock.index, alt.index) {
					t.Fatal("current semantic layout mismatch")
				}
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				for k := 0; k < 5; k++ {
					_, e = parseDeflateTranslate(wire)
					must(e)
				}
				oldWall := time.Since(start)
				runtime.ReadMemStats(&b)
				allocOld := b.TotalAlloc - a.TotalAlloc
				runtime.ReadMemStats(&a)
				start = time.Now()
				for k := 0; k < 5; k++ {
					_, e = l44Decode(packed)
					must(e)
				}
				nextWall := time.Since(start)
				runtime.ReadMemStats(&b)
				t.Logf("actual current legacy/compact five parses alloc=%d/%d wall=%s/%s", allocOld, b.TotalAlloc-a.TotalAlloc, oldWall, nextWall)
			}
			t.Logf("actual target=%d frames=%d members=%d legacy expanded=%d wire=%d accepted=%v compact expanded=%d wire=%d exact SHA=%x", len(target), len(alt.index.Frames), memberCount, legacyPlain, legacyBytes, legacyErr == nil, len(plain), len(packed), sha256.Sum256(target))
		})
	}
}
