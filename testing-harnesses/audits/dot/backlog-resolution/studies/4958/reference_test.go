package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

type lz4Input4958 struct {
	Name, File, SHA     string
	Bytes, Rows, Groups int
}
type lz4Receipt4958 struct {
	Recipe, Members, Source          string
	Logical, Opaque, Pages, MembersN int
	Dict                             bool
	Alloc, ElapsedNS                 uint64
}

func lz4Inputs4958(t *testing.T) []lz4Input4958 {
	b, e := os.ReadFile("/tmp/zs-resume/studies/4958/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var a []lz4Input4958
	if e = json.Unmarshal(b, &a); e != nil || len(a) != 5 {
		t.Fatal("actual sources", e)
	}
	return a
}
func lz4Encode4958(t *testing.T, x lz4Input4958) lz4Receipt4958 {
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4958_ROOT"), x.File))
	if e != nil {
		t.Fatal(e)
	}
	if len(b) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
		t.Fatal("source identity")
	}
	components := map[repPQID][]byte{}
	emit := func(_ string, id repPQID, p []byte) error {
		if sha256.Sum256(p) != id {
			return fmt.Errorf("emitted identity")
		}
		if old, ok := components[id]; ok && !bytes.Equal(old, p) {
			return fmt.Errorf("component conflict")
		}
		components[id] = bytes.Clone(p)
		return nil
	}
	get := func(id repPQID) ([]byte, error) {
		p, ok := components[id]
		if !ok {
			return nil, fmt.Errorf("missing component")
		}
		return p, nil
	}
	runtime.GC()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	start := time.Now()
	recipe, _, stat, e := repPQEncode(bytes.NewReader(b), int64(len(b)), repPQOptions{Limits: repStructuredParquetLimits()}, emit)
	elapsed := time.Since(start)
	runtime.ReadMemStats(&m1)
	if e != nil || stat.LogicalChunks == 0 || stat.LogicalPages == 0 {
		t.Fatal("actual codec path", x.Name, stat.LogicalChunks, stat.LogicalPages, e)
	}
	var out bytes.Buffer
	if e = repPQDecode(&out, recipe, get, repStructuredParquetLimits()); e != nil || !bytes.Equal(out.Bytes(), b) {
		t.Fatal("whole original", x.Name, e)
	}
	for _, off := range []int{0, len(b) / 3, len(b) - 1} {
		n := min(4096, len(b)-off)
		var q bytes.Buffer
		_, e = repPQDecodeRange(&q, recipe, get, int64(off), int64(n), repStructuredParquetLimits())
		if e != nil || !bytes.Equal(q.Bytes(), b[off:off+n]) {
			t.Fatal("selected original", x.Name, off, e)
		}
	}
	var ids [][32]byte
	for id := range components {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return bytes.Compare(ids[i][:], ids[j][:]) < 0 })
	h := sha256.New()
	for _, id := range ids {
		h.Write(id[:])
	}
	return lz4Receipt4958{Recipe: fmt.Sprintf("%x", sha256.Sum256(recipe)), Members: fmt.Sprintf("%x", h.Sum(nil)), Source: x.SHA, Logical: stat.LogicalChunks, Opaque: stat.OpaqueChunks, Pages: stat.LogicalPages, MembersN: len(ids), Dict: hcBrotliz3_theDict.Load() != nil, Alloc: m1.TotalAlloc - m0.TotalAlloc, ElapsedNS: uint64(elapsed.Nanoseconds())}
}
func TestBacklogParquetLZ4Cold4958(t *testing.T) {
	inputs := lz4Inputs4958(t)
	if name := os.Getenv("ZS4958_CHILD"); name != "" {
		lz44958Skip = os.Getenv("ZS4958_MODE") == "candidate"
		if hcBrotliz3_theDict.Load() != nil {
			t.Fatal("not cold")
		}
		for _, x := range inputs {
			if x.Name == name {
				r := lz4Encode4958(t, x)
				expect := !lz44958Skip || strings.HasPrefix(x.Name, "brotli")
				if r.Dict != expect {
					t.Fatal("dictionary state", r.Dict, expect)
				}
				// Real Brotli following a candidate LZ4-only session must still initialize and decode.
				if lz44958Skip && !expect && x.Name == "lz4-small" {
					b := lz4Encode4958(t, inputs[len(inputs)-1])
					if !b.Dict {
						t.Fatal("Brotli not initialized")
					}
				}
				q, _ := json.Marshal(r)
				fmt.Printf("RECEIPT4958 %s\n", q)
				return
			}
		}
		t.Fatal("input not found")
	}
	for _, x := range inputs {
		var stock *lz4Receipt4958
		for pair := 0; pair < 3; pair++ {
			for flip := 0; flip < 2; flip++ {
				mode := "stock"
				if (pair+flip)%2 == 1 {
					mode = "candidate"
				}
				cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogParquetLZ4Cold4958$", "-test.v")
				cmd.Env = append(os.Environ(), "ZS4958_CHILD="+x.Name, "ZS4958_MODE="+mode)
				raw, e := cmd.CombinedOutput()
				if e != nil {
					t.Fatal(x.Name, mode, e, string(raw))
				}
				var receipt lz4Receipt4958
				for _, line := range strings.Split(string(raw), "\n") {
					if strings.HasPrefix(line, "RECEIPT4958 ") {
						if e = json.Unmarshal([]byte(strings.TrimPrefix(line, "RECEIPT4958 ")), &receipt); e != nil {
							t.Fatal(e)
						}
					}
				}
				if receipt.Recipe == "" {
					t.Fatal("no receipt", string(raw))
				}
				t.Logf("%s pair=%d mode=%s %+v", x.Name, pair, mode, receipt)
				exact := receipt
				exact.Alloc = 0
				exact.ElapsedNS = 0
				exact.Dict = false
				if stock == nil {
					stock = &exact
				} else if exact != *stock {
					t.Fatal("metadata or source inequality", exact, *stock)
				}
			}
		}
	}
}
