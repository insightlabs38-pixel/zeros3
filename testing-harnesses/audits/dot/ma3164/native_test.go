package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma3164CPU() int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		panic(err)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA3164PhysicalRepairBareFile(t *testing.T) {
	root := os.Getenv("MA3164_FIXTURES")
	if root == "" {
		t.Fatal("verified archive required")
	}
	f, e := os.Open(filepath.Join(root, "lr735", "fixture", "curl-8.24.0.tar.gz"))
	mustOK(t, e)
	gr, e := gzip.NewReader(f)
	mustOK(t, e)
	data, e := io.ReadAll(io.LimitReader(gr, 12<<20))
	mustOK(t, e)
	mustOK(t, gr.Close())
	mustOK(t, f.Close())
	if len(data) != 12<<20 {
		t.Fatal("short release archive")
	}
	var bodies [][]byte
	seen := map[[32]byte]bool{}
	for len(data) > 0 {
		b := data[:min(len(data), 128<<10)]
		data = data[len(b):]
		sum := sha256.Sum256(b)
		if !seen[sum] {
			seen[sum] = true
			bodies = append(bodies, b)
		}
	}
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	defer s.Close()
	p, rows := fb07AddRawPack(t, s, bodies...)
	if p.size < 10<<20 {
		t.Fatal("repair pack too small")
	}
	old, e := os.ReadFile(p.path)
	mustOK(t, e)
	want := sha256.Sum256(old)
	old = nil
	packs, e := listPackInventory(dir, s.formatSnapshot().StoreFormatVersion)
	mustOK(t, e)
	if len(packs) != 1 || packs[0].path != p.path {
		t.Fatal("unexercised pack file")
	}
	rec := rows[len(rows)/2]
	req := map[int]packScrubIssue{len(rows) / 2: {SHA256: hex.EncodeToString(rec.sha[:]), Length: rec.logical, Offset: rec.off}}
	for r, order := range [7][3]int{{0, 1, 2}, {2, 0, 1}, {1, 2, 0}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}, {1, 2, 0}} {
		for _, a := range order {
			fb07FlipPackByte(t, p.path, int64(rec.off)-rec.recHdr())
			var result packScrubRepairReport
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start, cpu := time.Now(), ma3164CPU()
			var n int
			var err error
			if a == 1 {
				n, err = s.ma3164FilePack(t.Context(), packs[0], req, nil, map[[32]byte][]byte{}, &result)
			} else {
				n, err = s.ma3164BaselinePack(t.Context(), packs[0], req, nil, map[[32]byte][]byte{}, &result)
			}
			cpu = ma3164CPU() - cpu
			wall := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&after)
			mustOK(t, err)
			if n != 1 || result.PeerRecords != 0 {
				t.Fatal("real targeted repair not exercised")
			}
			v, err := os.ReadFile(p.path)
			mustOK(t, err)
			if int64(len(v)) != p.size || sha256.Sum256(v) != want {
				t.Fatal("physical repair bytes differ")
			}
			t.Logf("MA3164_LANE round=%d arm=%d bytes=%d cpu=%d wall=%d allocated=%d", r, a, p.size, cpu, wall, after.TotalAlloc-before.TotalAlloc)
		}
	}
	mustOK(t, s.Close())
	re, e := OpenStore(dir)
	mustOK(t, e)
	defer re.Close()
	b, e := os.ReadFile(p.path)
	mustOK(t, e)
	if sha256.Sum256(b) != want {
		t.Fatal("physical bytes differ after reopening")
	}
	t.Log("MA3164 exact whole repair runs=21")
}
