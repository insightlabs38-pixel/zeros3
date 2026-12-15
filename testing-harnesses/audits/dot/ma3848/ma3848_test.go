package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestMA3848GitFullRootStream(t *testing.T) {
	for _, d := range []struct {
		name, dir, ofs string
		count          int
	}{{"go", os.Getenv("MA3848_GO"), os.Getenv("MA3848_GO_OFS"), 13}, {"zlib", os.Getenv("MA3848_C"), filepath.Join(os.Getenv("MA3848_C"), "ofs.pack"), 29}} {
		b, e := os.ReadFile(filepath.Join(d.dir, "ids"))
		mustOK(t, e)
		want := strings.Fields(string(b))
		if len(want) != d.count {
			t.Fatal("strict native roster length differs")
		}
		for _, name := range []string{"default", "ofs", "full"} {
			t.Run(d.name+"-"+name, func(t *testing.T) {
				path := filepath.Join(d.dir, name+".pack")
				if name == "ofs" {
					path = d.ofs
				}
				raw, e := os.ReadFile(path)
				mustOK(t, e)
				p, e := repGTParsePackAt(bytes.NewReader(raw), int64(len(raw)), repGTSHA1, repGTLimits{})
				mustOK(t, e)
				var demand int64
				of, rf := 0, 0
				for _, x := range p.Entries {
					demand += x.Size
					if x.Kind == repGTofsDelta {
						of++
					}
					if x.Kind == repGTrefDelta {
						rf++
					}
				}
				if name == "default" && (rf == 0 || of != 0) || name == "ofs" && (of == 0 || rf != 0) || name == "full" && (of != 0 || rf != 0) {
					t.Fatal("fixture has wrong delta kind")
				}
				var x, y runtime.MemStats
				runtime.ReadMemStats(&x)
				stats, e := p.Resolve()
				runtime.ReadMemStats(&y)
				mustOK(t, e)
				if stats.Delta != of+rf || stats.Full+stats.Delta != d.count || stats.Inflated != demand {
					t.Fatalf("inflation stats changed: %+v", stats)
				}
				ids := make([]string, 0, len(p.Entries))
				for i, x := range p.Entries {
					ids = append(ids, hex.EncodeToString(x.ID))
					body, e := p.Object(i, nil)
					mustOK(t, e)
					if int64(len(body)) != x.RSize || !bytes.Equal(repGTObjectID(p.Algo, x.Type, body), x.ID) {
						t.Fatal("verified object replay differs")
					}
					if !x.IsDelta() && (x.Base != -1 || x.Depth != 0 || x.Type != repGTObjType(x.Kind)) {
						t.Fatal("resolved root identity geometry differs")
					}
				}
				slices.Sort(ids)
				if !slices.Equal(ids, want) {
					t.Fatal("resolved identities differ from strict Git")
				}
				t.Logf("MA3848 exact: corpus=%s variant=%s objects=%d refs=%d ofs=%d infl=%d alloc=%d", d.name, name, len(ids), rf, of, demand, y.TotalAlloc-x.TotalAlloc)
			})
		}
	}
}
