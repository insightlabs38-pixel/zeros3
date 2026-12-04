package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func lr18Rows(t testing.TB, shape, representation string) []lr18Manifest {
	t.Helper()
	root := os.Getenv("LR18_WIRES")
	if root == "" {
		t.Skip("set LR18_WIRES to MA28 verified native fixtures")
	}
	f, e := os.Open(filepath.Join(root, shape+"-full-false"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var rows []lr18Manifest
	_, e = readBundle(f, bundleSink{manifest: func(id string, data []byte) error {
		raw := bytes.Clone(data)
		if representation != "native" {
			var m manifestV1
			if e := unmarshalManifest(data, &m); e != nil {
				return e
			}
			if representation == "json" || representation == "mixed" && len(rows)%3 != 0 {
				raw, e = json.Marshal(m)
			} else {
				raw, e = encodeBinaryManifest(m)
			}
			if e != nil {
				return e
			}
		}
		rows = append(rows, lr18Manifest{id: id, raw: raw, want: sha256.Sum256(raw)})
		return nil
	}})
	if e != nil {
		t.Fatal(e)
	}
	return rows
}
func lr18Inventory(rows []lr18Manifest, arm string) ([]bundleChunkDesc, int, error) {
	var out []bundleChunkDesc
	hits := 0
	for _, v := range rows {
		effective := arm
		if arm == "adaptive" {
			effective = "canonical"
			if bytes.HasPrefix(v.raw, []byte(manifestBinMagic)) {
				effective = "binary-view"
			}
		}
		var hit bool
		var e error
		out, hit, e = lr18Plan(out, v, effective)
		if e != nil {
			return nil, hits, e
		}
		if hit {
			hits++
		}
	}
	return out, hits, nil
}
func lr18Finger(rows []bundleChunkDesc) [32]byte {
	h := sha256.New()
	var b [36]byte
	for _, v := range rows {
		copy(b[:32], v.sha[:])
		binary.BigEndian.PutUint32(b[32:], v.length)
		h.Write(b[:])
	}
	var out [32]byte
	h.Sum(out[:0])
	return out
}

var lr18Arms = []string{"stock", "json-v2-compat", "json-v2-default", "canonical", "binary-view", "adaptive"}

func TestLR18NativePlans(t *testing.T) {
	for _, shape := range []string{"tiny", "catalog", "shared", "wide"} {
		for _, rep := range []string{"native", "json", "binary", "mixed"} {
			t.Run(shape+"/"+rep, func(t *testing.T) {
				src := lr18Rows(t, shape, rep)
				want, _, e := lr18Inventory(src, "stock")
				if e != nil {
					t.Fatal(e)
				}
				d := lr18Finger(want)
				n, b := 0, 0
				for _, v := range src {
					n += len(v.raw)
					if bytes.HasPrefix(v.raw, []byte(manifestBinMagic)) {
						b++
					}
				}
				fmt.Printf("CORPUS %s %s %d %d %d %d %x\n", shape, rep, len(src), b, len(want), n, d)
				for _, a := range lr18Arms {
					out, hits, e := lr18Inventory(src, a)
					if e != nil || !slices.Equal(out, want) {
						t.Fatalf("plan %s: %v", a, e)
					}
					fmt.Printf("PLAN %s %s %s %d %x\n", shape, rep, a, hits, lr18Finger(out))
				}
			})
		}
	}
}
func TestLR18PrettyProfileFallsBack(t *testing.T) {
	rows := lr18Rows(t, "tiny", "json")
	for _, v := range rows {
		var buffer bytes.Buffer
		if e := json.Indent(&buffer, v.raw, "", "  "); e != nil {
			t.Fatal(e)
		}
		v.raw = buffer.Bytes()
		v.want = sha256.Sum256(v.raw)
		st, _, e := lr18Plan(nil, v, "stock")
		if e != nil {
			t.Fatal(e)
		}
		next, hit, e := lr18Plan(nil, v, "canonical")
		if e != nil || hit || !slices.Equal(st, next) {
			t.Fatal("pretty profile must preserve validated fallback", e)
		}
	}
}
func BenchmarkLR18Inventory(b *testing.B) {
	for _, shape := range []string{"catalog", "wide"} {
		for _, rep := range []string{"native", "json", "binary", "mixed"} {
			b.Run(shape+"/"+rep, func(b *testing.B) {
				data := lr18Rows(b, shape, rep)
				size := 0
				for _, v := range data {
					size += len(v.raw)
				}
				for _, arm := range lr18Arms {
					b.Run(arm, func(b *testing.B) {
						b.ReportAllocs()
						b.SetBytes(int64(size))
						var out []bundleChunkDesc
						var hits int
						var e error
						for b.Loop() {
							out, hits, e = lr18Inventory(data, arm)
							if e != nil {
								b.Fatal(e)
							}
						}
						b.ReportMetric(float64(hits), "hits")
						b.ReportMetric(float64(len(out)), "occurrences")
					})
				}
			})
		}
	}
}

// Verification-level control keeps the whole native parser and footer while
// comparing input transport independently of the inventory implementation.
func TestLR18ArchivedWireReceipt(t *testing.T) {
	root := os.Getenv("LR18_WIRES")
	if root == "" {
		t.Skip("native fixture missing")
	}
	f, e := os.Open(filepath.Join(root, "wide-full-false"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	h := sha256.New()
	r := io.TeeReader(f, h)
	s, e := readBundle(r, bundleSink{})
	if e != nil {
		t.Fatal(e)
	}
	fmt.Printf("ARCHIVE %x %d %d %d\n", h.Sum(nil), s.BundleBytes, s.ChunkOccurrences, s.UniqueChunks)
}
