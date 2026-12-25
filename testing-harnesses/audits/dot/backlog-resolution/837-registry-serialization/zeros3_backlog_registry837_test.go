package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func cpu837() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

// Test-only specialization of an owned, validated, fixed native struct.
// Entire canonical digest input remains ordinary encoding/json output,
// only the second identical marshal is replaced with exact terminal fill.
func registry837(g *remoteRegistry) ([]byte, error) {
	if e := g.validate(); e != nil {
		return nil, e
	}
	g.Sum = ""
	raw, e := json.Marshal(g)
	if e != nil {
		return nil, e
	}
	if !bytes.HasSuffix(raw, []byte(`"sha256":""}`)) {
		return sealJSON(g, &g.Sum)
	}
	d := sha256.Sum256(raw)
	g.Sum = hex.EncodeToString(d[:])
	raw = append(raw[:len(raw)-2], g.Sum...)
	raw = append(raw, '"', '}')
	return raw, nil
}

func TestBacklogRegistry837(t *testing.T) {
	data, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_837_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(data) < 1<<20 {
		t.Fatal(e)
	}
	now := time.Unix(1700000000, 0).UTC()
	for _, geometry := range [][2]int{{0, 0}, {16, 0}, {1024, 128}, {8192, 4096}} {
		nr, nt := geometry[0], geometry[1]
		t.Run(fmt.Sprint(geometry), func(t *testing.T) {
			g := remoteRegistry{Format: remoteRegistryVersion, Repository: strings.Repeat("1", 32), StoreID: "owned-serialization-fixture", Bucket: "test", Prefix: "quotes-\"-<&>-雪/", Generation: 7, Prev: strings.Repeat("2", 64), OwnerEpoch: 1, Instance: strings.Repeat("3", 32), Updated: now.Format(time.RFC3339), Roots: []remoteRootRef{}, Released: []remoteReleased{}}
			// Synthetic chronological registry built from actual source-derived bytes and
			// actual native serialized / decoded root manifest records, never a remote backup.
			for i := 0; i < nr; i++ {
				at := (i * 113) % (len(data) - 8192)
				body := data[at : at+8192]
				h := sha256.Sum256(body)
				inv := sha256.Sum256(body[:4096])
				tm := now.Add(time.Duration(i) * time.Second)
				id := fmt.Sprintf("%s-%016x", tm.Format("20060102-150405"), i)
				m := remoteRootManifest{Repository: g.Repository, Backup: id, StoreID: g.StoreID, Created: tm, InventorySHA256: inv, InventoryBytes: 4096, Entries: []remoteRootEntry{{Kind: 2, ID: h, SHA256: h, Size: int64(len(body))}}}
				encoded, e := m.encode()
				if e != nil {
					t.Fatal(e)
				}
				decoded, e := decodeRemoteRootManifest(encoded)
				if e != nil || len(decoded.Entries) != 1 || decoded.Entries[0] != m.Entries[0] {
					t.Fatal("native manifest proof", e)
				}
				mh := sha256.Sum256(encoded)
				source := []string{"ordinary", "Unicode 雪", "literal \"quote\" and <tag> & line\n", `{"sha256":""}`}[i%4]
				g.Roots = append(g.Roots, remoteRootRef{ID: id, ManifestSHA256: hex.EncodeToString(mh[:]), ManifestBytes: int64(len(encoded)), InventorySHA256: hex.EncodeToString(inv[:]), Objects: 1, ObjectBytes: int64(len(body)), Created: tm.Format(time.RFC3339), Source: source})
			}
			for i := 0; i < nt; i++ {
				tm := now.Add(time.Duration(i-nt) * time.Second)
				id := fmt.Sprintf("%s-%016x", tm.Format("20060102-150405"), i)
				g.Released = append(g.Released, remoteReleased{ID: id, Released: now.Format(time.RFC3339)})
			}
			stock := g
			expected, e := stock.encode()
			if e != nil {
				t.Fatal(e)
			}
			if len(expected) > remoteRegistryMaxBytes {
				t.Fatal("fixture too wide")
			}
			alternative := g
			got, e := registry837(&alternative)
			if e != nil || !bytes.Equal(expected, got) || stock.Sum != alternative.Sum {
				t.Fatal("canonical full bytes", e)
			}
			opened, e := decodeRemoteRegistry(got)
			if e != nil || !reflect.DeepEqual(*opened, stock) {
				t.Fatal("unchanged native verifier", e)
			}
			for rep := 0; rep < 8; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					cpu := cpu837()
					x := g
					if mode == 0 {
						got, e = x.encode()
					} else {
						got, e = registry837(&x)
					}
					wall := time.Since(at)
					cpu = cpu837() - cpu
					runtime.ReadMemStats(&b)
					if e != nil || !bytes.Equal(got, expected) || x.Sum != stock.Sum {
						t.Fatal("exact encoded bytes", e)
					}
					t.Logf("registry837 roots=%d released=%d rep=%d mode=%d bytes=%d alloc=%d cpu=%s wall=%s", nr, nt, rep, mode, len(got), b.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
		})
	}
}
