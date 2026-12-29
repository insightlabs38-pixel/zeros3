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

func TestBacklogCompiledDescriptor3634(t *testing.T) {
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
		strides := []int{16384, 1536, 1408, 1280}
		if p.name == "elf" {
			strides = []int{4096, 2560}
		}
		for _, stride := range strides {
			profiles = append(profiles, profile{p.name, p.raw, p.raw, stride, "exact"})
		}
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

			var chunks []chunkRef
			for _, m := range members[:len(parts)] {
				chunks = append(chunks, chunkRef{SHA256: fmt.Sprintf("%x", m.SHA), Length: m.Size})
			}
			bm := manifestV1{ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(base)), TotalLength: int64(len(base)), ManifestUUID: "actual-base", Chunks: chunks}
			tm := manifestV1{ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(target)), TotalLength: int64(len(target)), ManifestUUID: "actual-target"}
			candidate, e := prepareCompiledAuthority(context.Background(), bm, tm, base, target, p.Mode)
			if e != nil || candidate == nil {
				t.Fatal("actual compiled producer", e)
			}
			if candidate.root.Rep != sha256.Sum256(body) {
				t.Fatal("original logical root identity")
			}
			for id, p := range candidate.records {
				if len(p) > repDirectMax || sha256.Sum256(p) != id {
					t.Fatal("physical record identity and limit")
				}
			}
			d := candidate.root.Descs[candidate.root.Rep]
			if len(body) <= repDirectMax {
				if d != nil || !bytes.Equal(candidate.records[candidate.root.Rep], body) {
					t.Fatal("ordinary direct root changed")
				}
			} else {
				if d == nil || d.Size != int64(len(body)) {
					t.Fatal("virtual root absent")
				}
				if _, ok := candidate.records[candidate.root.Rep]; ok {
					t.Fatal("logical oversize root staged")
				}
				var rebuilt []byte
				for _, r := range d.Refs {
					b := candidate.records[r.SHA]
					if len(b) != int(r.Len) {
						t.Fatal("ref length")
					}
					rebuilt = append(rebuilt, b...)
				}
				if !bytes.Equal(rebuilt, body) {
					t.Fatal("logical root replay")
				}
			}
			t.Logf("actual producer %s stride=%d logical=%d descriptor=%v records=%d frames=%d exact original commitment", p.Name, p.Stride, len(body), d != nil, len(candidate.records), len(candidate.frames))
			if compiledDescriptorNative3634 != nil {
				compiledDescriptorNative3634(t, target, candidate, body)
			}

		})
	}
}

var compiledDescriptorNative3634 func(*testing.T, []byte, *compiledAuthCandidate, []byte)
