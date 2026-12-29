package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Construct the same existing ZVN2 relative node grammar using one data
// chunk and repeated full subtrees, memoized by level and coverage.
func stageRepeatDAG3649(w *VolumeWriter, pattern []byte) (VolumeCommitStats, int, error) {
	geo := w.view.geo
	blocks := geo.blocks(w.size)
	st := VolumeCommitStats{}
	k := w.s.newVolSink(64<<10, &st)
	defer k.abort()
	chunkBytes := max(int64(64<<10), geo.block())
	data := make([]byte, int(chunkBytes))
	for i := range data {
		data[i] = pattern[i%len(pattern)]
	}
	sum := sha256.Sum256(data)
	if e := k.put(sum, data, false); e != nil {
		return st, 0, e
	}
	per := uint64(chunkBytes / geo.block())
	type key struct {
		level  int
		blocks uint64
	}
	memo := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, n uint64) (volChild, error) {
		if n == 0 || n > geo.span(level) {
			return volChild{}, fmt.Errorf("repeat coverage")
		}
		m := key{level, n}
		if x, ok := memo[m]; ok {
			return x, nil
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		if level == 0 {
			for at := uint64(0); at < n; {
				c := min(n-at, per)
				node.rows = append(node.rows, volRow{start: at, n: c, sum: sum, clen: uint32(chunkBytes), kind: volData, log: geo.blockLog})
				at += c
			}
		} else {
			span := geo.span(level - 1)
			for at := uint64(0); at < n; {
				c := min(span, n-at)
				child, e := build(level-1, c)
				if e != nil {
					return volChild{}, e
				}
				node.kids = append(node.kids, volKid{slot: int(at / span), volChild: child})
				at += c
			}
		}
		body := node.encode()
		id := sha256.Sum256(body)
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(id, body, true); e != nil {
			return volChild{}, e
		}
		x := volChild{ref: volRef{sum: id, n: uint32(len(body)), level: uint8(level)}, data: n}
		memo[m] = x
		return x, nil
	}
	level := 0
	for geo.span(level) < blocks {
		level++
	}
	root, e := build(level, blocks)
	if e != nil {
		return st, 0, e
	}
	if e = k.flush(); e != nil {
		return st, 0, e
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return st, len(memo), nil
}
func TestBacklogFullCaptureClosure3671(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		RawSHA              string `json:"raw_sha"`
		ExternalFull        bool   `json:"external_full"`
		Logical             int64
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, p := range rows {
		if !p.ExternalFull {
			continue
		}
		t.Run(p.Name, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			raw, e := os.ReadFile(p.Path)
			must(e)
			if fmt.Sprintf("%x", sha256.Sum256(raw)) != p.WireSHA {
				t.Fatal("pinned source")
			}
			pattern, e := hex.DecodeString(p.Pattern)
			must(e)
			s, e := OpenStore(t.TempDir())
			must(e)
			defer s.Close()
			w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
			must(e)
			func() { defer s.beginOp()(); _, _, e = stageRepeatDAG3649(w, pattern); must(e) }()
			r, e := w.Commit()
			must(e)
			must(w.Close())
			series := newUUIDv7()
			c, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), New: true, Name: "repeat", Members: []CaptureMember{{Name: "volume", Kind: "volume", ID: r.Volume}}}, nil)
			must(e)
			plan := func(c *CaptureResult, base *captureSide, need []changesNeed) {
				now, e := s.captureSideAt(c.Series, c.Generation)
				must(e)
				defer now.hold.close()
				root := archiveRoot{Kind: "tree", ID: c.Series, Generation: c.Generation}
				_, e = now.hold.open(s, &root)
				must(e)
				stock, e := s.planChangesStock3671(c, now, base, need)
				must(e)
				got, e := s.planChanges(c, now, base, need)
				must(e)
				if !reflect.DeepEqual(stock, got) {
					t.Fatalf("native plan differs stock data %d metadata %d vs new %d/%d", len(stock.data), len(stock.meta), len(got.data), len(got.meta))
				}
				t.Logf("exact complete plan base=%v data=%d meta=%d", base != nil, len(got.data), len(got.meta))
			}
			plan(c, nil, nil)
			var out bytes.Buffer
			_, e = s.ExportChanges(c.Series, c.Generation, 0, true, archLZMA, 1, &out, nil)
			must(e)
			path := filepath.Join(t.TempDir(), "full.zip")
			must(os.WriteFile(path, out.Bytes(), 0600))
			_, e = inspectChanges(path, true)
			must(e)
			from, doc, e := openChanges(path)
			must(e)
			defer closeBundles(from)
			if doc.Commit != c.Commitment {
				t.Fatal("capture commitment")
			}
			rr, e := from.VolumeOpenReader(r.Volume, r.Gen)
			must(e)
			h := sha256.New()
			_, e = io.Copy(h, io.NewSectionReader(rr, 0, p.Logical))
			must(e)
			must(rr.Close())
			if fmt.Sprintf("%x", h.Sum(nil)) != p.RawSHA {
				t.Fatal("complete archive volume SHA")
			}
			w2, e := s.VolumeOpenWriter(r.Volume, r.Gen)
			must(e)
			_, e = w2.WriteAt(bytes.Repeat([]byte{0xa7}, 4096), 17*4096)
			must(e)
			_, e = w2.Commit()
			must(e)
			must(w2.Close())
			c2, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, nil)
			must(e)
			base, needs, e := s.changesBase(c2, c.Generation)
			must(e)
			defer base.hold.close()
			plan(c2, base, needs)
			t.Logf("exact actual full archive=%d bytes and unchanged base-relative plan", out.Len())
		})
	}
}
