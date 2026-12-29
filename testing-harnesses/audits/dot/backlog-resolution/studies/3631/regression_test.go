package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogLegacyTranslationBoundary3631(t *testing.T) {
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
		for _, stride := range []int{3072, 2560, 2304, 2048, 1792, 1664, 1536, 1408, 1280} {
			profiles = append(profiles, profile{p.name, p.raw, p.raw, stride, "exact"})
		}
	}
	for _, mode := range []string{"exact", "relative", "distance-corrected"} {
		profiles = append(profiles, profile{"changed-http", old, newer, 4096, mode})
	}
	for _, p := range profiles {
		t.Run(fmt.Sprintf("%s-%d-%s", p.Name, p.Stride, p.Mode), func(t *testing.T) {
			base, target := gz(p.Base, p.Stride), gz(p.Target, p.Stride)
			data := map[[32]byte][]byte{}
			add := func(b []byte) [32]byte { id := sha256.Sum256(b); data[id] = bytes.Clone(b); return id }
			var parts []repMember
			for off := 0; off < len(base); off += 32768 {
				b := base[off:min(len(base), off+32768)]
				parts = append(parts, repMember{Role: repStored, SHA: add(b), Size: int64(len(b))})
			}
			wire, members, _, e := compileDeflateTranslation(context.Background(), base, target, p.Mode, parts, add)
			if e != nil {
				t.Logf("legacy compiler refused actual %s stride=%d: %v", p.Name, p.Stride, e)
				return
			}
			plan, e := parseDeflateTranslate(wire)
			if e != nil {
				t.Fatal(e)
			}
			record := repObject{Kind: repKindDeflateTranslate, Size: int64(len(target)), Members: members, Recipe: wire}
			body, e := record.marshal()
			if e != nil {
				t.Fatal(e)
			}
			fetch := func(id [32]byte) ([]byte, error) {
				b, ok := data[id]
				if !ok || sha256.Sum256(b) != id {
					return nil, fmt.Errorf("member identity")
				}
				return b, nil
			}
			out, _, e := plan.read(0, len(target), len(wire), fetch)
			if e != nil || !bytes.Equal(out, target) {
				t.Fatal("legacy actual recipe mismatch", e)
			}
			t.Logf("actual legacy %s stride=%d frame=%d recipe=%d complete=%d exceeds packed cap=%v exact SHA=%x", p.Name, p.Stride, len(plan.index.Frames), len(wire), len(body), len(body) > repDirectMax, sha256.Sum256(target))
			if len(body) > repDirectMax && legacyOversizeNative3631 != nil {
				legacyOversizeNative3631(t, target, members, body, wire, data)
			}
		})
	}
}

var legacyOversizeNative3631 func(*testing.T, []byte, []repMember, []byte, []byte, map[[32]byte][]byte)
