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

func TestBacklogNativeCompiledDetached3642(t *testing.T) {
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	small, e := os.ReadFile(filepath.Join(root, "net/http/server.go"))
	if e != nil {
		t.Fatal(e)
	}
	paths, e := filepath.Glob(filepath.Join(root, "cmd/compile/internal/ssa/*.go"))
	if e != nil {
		t.Fatal(e)
	}
	var large []byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		large = append(large, b...)
		if len(large) >= 1<<20 {
			break
		}
	}
	if len(large) < 1<<20 {
		t.Fatal("actual source")
	}
	large = large[:1<<20]
	for _, profile := range []struct {
		name    string
		raw     []byte
		strides []int
	}{{"http", small, []int{4096, 8192}}, {"compiler-compact", large, []int{1536, 640}}} {
		t.Run(profile.name, func(t *testing.T) {
			var inputs []detachedDeflateInput
			for j, stride := range profile.strides {
				var buf bytes.Buffer
				w, e := gzip.NewWriterLevel(&buf, 6)
				if e != nil {
					t.Fatal(e)
				}
				w.Name = fmt.Sprintf("actual-%s-%d", profile.name, j)
				for off := 0; off < len(profile.raw); off += stride {
					if _, e = w.Write(profile.raw[off:min(len(profile.raw), off+stride)]); e != nil {
						t.Fatal(e)
					}
					if off+stride < len(profile.raw) {
						if e = w.Flush(); e != nil {
							t.Fatal(e)
						}
					}
				}
				if e = w.Close(); e != nil {
					t.Fatal(e)
				}
				wire := bytes.Clone(buf.Bytes())
				id := sha256.Sum256(wire)
				inputs = append(inputs, detachedDeflateInput{manifest: manifestV1{ObjectSHA256: fmt.Sprintf("%x", id), TotalLength: int64(len(wire)), ManifestUUID: fmt.Sprintf("actual-detached-%d", j)}, wire: wire})
			}
			candidates, e := prepareDetachedDeflate(context.Background(), inputs)
			if e != nil {
				t.Fatal("actual detached compact cohort", e)
			}
			if len(candidates) != len(inputs) {
				t.Fatal("detached candidate count")
			}
			for j, c := range candidates {
				var body []byte
				if d := c.root.Descs[c.root.Rep]; d != nil {
					for _, r := range d.Refs {
						b := c.records[r.SHA]
						if len(b) != int(r.Len) {
							t.Fatal("root ref length")
						}
						body = append(body, b...)
					}
				} else {
					body = c.records[c.root.Rep]
				}
				if sha256.Sum256(body) != c.root.Rep {
					t.Fatal("detached logical root")
				}
				rec, e := unmarshalRep(body, repProdLimits)
				if e != nil {
					t.Fatal(e)
				}
				p, e := parseDeflateTranslate(rec.Recipe)
				if e != nil || p.mode != translateRelativeMode {
					t.Fatal("detached metadata", e)
				}
				out, _, e := p.read(0, len(inputs[j].wire), len(rec.Recipe), func(id [32]byte) ([]byte, error) {
					b, ok := c.records[id]
					if !ok || sha256.Sum256(b) != id {
						return nil, fmt.Errorf("member identity")
					}
					return b, nil
				})
				if e != nil || !bytes.Equal(out, inputs[j].wire) {
					t.Fatal("detached exact", e)
				}
				t.Logf("actual detached %s stride=%d logical=%d descriptor=%v exact", profile.name, profile.strides[j], len(body), c.root.Descs[c.root.Rep] != nil)
				compact := rec.Recipe[4]&translateCompactBit != 0
				if profile.name == "compiler-compact" && j == 1 && (!compact || c.root.Descs[c.root.Rep] == nil) {
					t.Fatal("actual detached compact descriptor not exercised", len(rec.Recipe), len(body))
				}
				if profile.name == "http" && (compact || c.root.Descs[c.root.Rep] != nil) {
					t.Fatal("ordinary detached direct changed")
				}
				if compiledDescriptorNative3642 != nil {
					compiledDescriptorNative3642(t, inputs[j].wire, c, body)
				}
			}
		})
	}
}
