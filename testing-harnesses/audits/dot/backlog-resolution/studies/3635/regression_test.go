package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestCurrentLR51Codec3635(t *testing.T) {
	dir := "/workspace/scratch/59970b1bf780/zs-lr51-3635"
	f, e := os.Open(filepath.Join(dir, "manifest.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, e := r.ReadAll()
	if e != nil || len(rows) != 24 {
		t.Fatal(e, len(rows))
	}
	type source struct {
		Name, Family, Kind string
		Data               []byte
	}
	var corpus []source
	by := map[string]source{}
	for _, x := range rows[1:] {
		p, e := os.ReadFile(filepath.Join(dir, x[0]+".bin"))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(p)) != x[10] || len(p)%2 != 0 {
			t.Fatal("actual pinned model source", x[0], e)
		}
		v := source{x[0], x[1], "absolute", p}
		corpus = append(corpus, v)
		by[x[0]] = v
	}
	for _, x := range corpus {
		var other string
		if strings.HasPrefix(x.Name, "oa-") {
			other = "oc-" + strings.TrimPrefix(x.Name, "oa-")
		} else if strings.HasPrefix(x.Name, "ra-") {
			other = "rb-" + strings.TrimPrefix(x.Name, "ra-")
		} else {
			continue
		}
		b, ok := by[other]
		if !ok || len(b.Data) != len(x.Data) {
			continue
		}
		p := make([]byte, len(x.Data))
		for i := range p {
			p[i] = x.Data[i] ^ b.Data[i]
		}
		corpus = append(corpus, source{x.Name + "-xor-" + other, x.Family, "xor", p})
	}
	type metrics struct {
		Raw, Price      int64
		Calls, Fallback int
		NS, Alloc       uint64
	}
	type arm struct {
		Name   string
		Encode func([]byte) []byte
		Decode func([]byte, int) ([]byte, error)
	}
	arms := []arm{
		{"native-byte-planes", func(p []byte) []byte { return repMDPlaneChunks(p, 2, len(p)/2) }, func(b []byte, n int) ([]byte, error) {
			out := make([]byte, n)
			repMDunplane(out, b, 2)
			return out, nil
		}},
		{"native-FPE", func(p []byte) []byte {
			b, ok := ncNumcoreFPEEncode(ncNumcoreDBF16, p)
			if !ok {
				panic("FPE encode")
			}
			return b
		}, func(b []byte, n int) ([]byte, error) { return ncNumcoreFPEDecode(ncNumcoreDBF16, b, n/2) }},
		{"historical-Huffman", lr51ExpH, func(b []byte, n int) ([]byte, error) { out := make([]byte, n); return out, lr51UndoH(out, b[1:]) }},
		{"historical-window", lr51ExpWindow, func(b []byte, n int) ([]byte, error) { out := make([]byte, n); return out, lr51UndoWindow(out, b[1:]) }},
	}
	totals := map[string]map[string]*metrics{}
	for _, x := range corpus {
		for _, size := range []int{64 << 10, 256 << 10} {
			key := fmt.Sprintf("%s/%s/%d", x.Kind, x.Family, size)
			if totals[key] == nil {
				totals[key] = map[string]*metrics{}
			}
			for _, a := range arms {
				m := metrics{}
				for off := 0; off < len(x.Data); off += size {
					raw := x.Data[off:min(len(x.Data), off+size)]
					enc := a.Encode(raw)
					decode := a.Decode
					// Existing direct FPE choice preserves raw when its own payload loses.
					// Historical candidate frames exceeding the direct cap fall back to
					// ordinary native byte planes (same matched record geometry).
					if a.Name == "native-FPE" && len(enc) >= len(raw) {
						enc = raw
						decode = func(b []byte, n int) ([]byte, error) { return bytes.Clone(b), nil }
						m.Fallback++
					} else if len(enc) > repDirectMax {
						enc = arms[0].Encode(raw)
						decode = arms[0].Decode
						m.Fallback++
					}
					m.Raw += int64(len(enc))
					m.Price += packDeflateLen(enc)
					m.Calls++
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					st := time.Now()
					got, e := decode(enc, len(raw))
					m.NS += uint64(time.Since(st))
					runtime.ReadMemStats(&after)
					m.Alloc += after.TotalAlloc - before.TotalAlloc
					if e != nil || !bytes.Equal(got, raw) {
						t.Fatal("actual exact decode", x.Name, a.Name, e)
					}
				}
				t.Logf("source=%s family=%s kind=%s window=%d arm=%s encoded=%d current independent pack payload price=%d count=%d fallback=%d decode_ns=%d alloc=%d", x.Name, x.Family, x.Kind, size, a.Name, m.Raw, m.Price, m.Calls, m.Fallback, m.NS, m.Alloc)
				q := totals[key][a.Name]
				if q == nil {
					q = &metrics{}
					totals[key][a.Name] = q
				}
				q.Raw += m.Raw
				q.Price += m.Price
				q.Calls += m.Calls
				q.Fallback += m.Fallback
				q.NS += m.NS
				q.Alloc += m.Alloc
			}
		}
	}
	var keys []string
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, a := range arms {
			m := totals[k][a.Name]
			t.Logf("aggregate=%s arm=%s encoded=%d price=%d count=%d fallback=%d decoded_ns=%d alloc=%d", k, a.Name, m.Raw, m.Price, m.Calls, m.Fallback, m.NS, m.Alloc)
		}
	}
	t.Logf("actual pinned BF16 absolute=%d, actual correlated XOR=%d", len(rows)-1, len(corpus)-(len(rows)-1))
}
