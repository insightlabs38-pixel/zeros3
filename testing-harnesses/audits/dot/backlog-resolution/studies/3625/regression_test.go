package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativePlanSegment3625(t *testing.T) {
	root := t.TempDir()
	c := &rgPlanCache{dir: root, used: map[string]bool{}, small: map[string]*rgSmallEnt{}, gone: map[string]bool{}}
	base := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	files, err := filepath.Glob(filepath.Join(base, "*", "*.go"))
	if err != nil || len(files) < 256 {
		t.Fatal(err, len(files))
	}
	type row struct {
		name   string
		raw, z []byte
		key    [32]byte
	}
	var rows []row
	compress := func(raw []byte) []byte {
		var b bytes.Buffer
		w, e := flate.NewWriter(&b, flate.BestSpeed)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(raw); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		return b.Bytes()
	}
	for i, p := range files[:256] {
		raw, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		raw = raw[:min(1024, len(raw))]
		key := sha256.Sum256([]byte(p))
		z := compress(raw)
		name := rgPlanName('F', key)
		rows = append(rows, row{name, raw, z, key})
		c.setSmall(name, &rgSmallEnt{payload: z, fresh: true})
		if i == 127 {
			c.flushSmall()
		}
	}
	c.flushSmall()
	old, err := filepath.Glob(filepath.Join(root, "B*"))
	if err != nil || len(old) < 1 {
		t.Fatal(err, old)
	}
	verify := func(x *rgPlanCache) {
		t.Helper()
		if len(x.small) != len(rows) {
			t.Fatalf("live size %d want %d", len(x.small), len(rows))
		}
		var n int64
		for _, r := range rows {
			v := x.small[r.name]
			if v == nil || !bytes.Equal(v.payload, r.z) {
				t.Fatal("payload", r.name)
			}
			rd := flate.NewReader(bytes.NewReader(v.payload))
			b, e := io.ReadAll(rd)
			rd.Close()
			if e != nil || !bytes.Equal(b, r.raw) {
				t.Fatal("decoded", r.name, e)
			}
			n += int64(37 + len(r.z))
		}
		if x.liveBytes != n || x.freshBytes != 0 || len(x.gone) != 0 {
			t.Fatal("accounting", x.liveBytes, n, x.freshBytes, len(x.gone))
		}
	}
	healthy := &rgPlanCache{dir: root}
	healthy.loadSmall()
	verify(healthy)
	if healthy.st.Corrupt != 0 {
		t.Fatal("healthy corruption")
	}
	// Local recovery fixture: take a normal native replacement generation, then
	// append an incomplete tail while recomputing the outer integrity field. The
	// entire damaged generation should be ignored, not partially applied.
	rep := &rgPlanCache{dir: t.TempDir(), small: map[string]*rgSmallEnt{}, gone: map[string]bool{}, used: map[string]bool{}}
	rep.setSmall(rows[0].name, &rgSmallEnt{payload: compress(rows[1].raw), fresh: true})
	rep.gone[rows[2].name] = true
	rep.flushSmall()
	newest, e := filepath.Glob(filepath.Join(rep.dir, "B*"))
	if e != nil || len(newest) != 1 {
		t.Fatal(e, newest)
	}
	wire, e := os.ReadFile(newest[0])
	if e != nil {
		t.Fatal(e)
	}
	// Healthy replacement generation is independently checked before mutation.
	if _, ok := rgPlanSmallRecords(wire); !ok {
		t.Fatal("healthy replacement")
	}
	damaged := append([]byte(nil), wire[:len(wire)-4]...)
	damaged = append(damaged, 0)
	damaged = binary.LittleEndian.AppendUint32(damaged, crc32.Checksum(damaged, castagnoliTable))
	bad := filepath.Join(root, "Bzzzz-damaged")
	if e = os.WriteFile(bad, damaged, 0600); e != nil {
		t.Fatal(e)
	}
	loaded := &rgPlanCache{dir: root}
	start := time.Now()
	loaded.loadSmall()
	elapsed := time.Since(start)
	verify(loaded)
	if loaded.st.Corrupt != 1 || loaded.segBytes != healthy.segBytes || len(loaded.segs) != len(healthy.segs) {
		t.Fatal("damaged accounting")
	}
	if _, e = os.Stat(bad); !os.IsNotExist(e) {
		t.Fatal("damaged cache file retained", e)
	}
	t.Logf("native %d actual source-derived payloads %d healthy segment bytes, complete older view preserved after damaged later segment; load %s", len(rows), loaded.segBytes, elapsed)
}
