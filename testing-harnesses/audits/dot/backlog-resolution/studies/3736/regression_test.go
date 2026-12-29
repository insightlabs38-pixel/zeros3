package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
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
func TestBacklogLegacyRepeatArchiveFixture3736(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	must(e)
	var rows []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		RawSHA              string `json:"raw_sha"`
		Logical             int64
	}
	must(json.Unmarshal(b, &rows))
	var selected bool
	for _, p := range rows {
		if p.Name != "radix" {
			continue
		}
		selected = true
		wire, e := os.ReadFile(p.Path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(wire)) != p.WireSHA {
			t.Fatal("source identity")
		}
		pattern, e := hex.DecodeString(p.Pattern)
		must(e)
		s, e := OpenStore(t.TempDir())
		must(e)
		defer s.Close()
		w, e := s.volumeCreateWriter(p.Logical, VolumeGeometry{})
		must(e)
		func() { defer s.beginOp()(); _, _, e = stageRepeatDAG3649(w, pattern); must(e) }()
		root, e := w.Commit()
		must(e)
		must(w.Close())
		var out bytes.Buffer
		_, e = writeArchive(s, nil, []archiveRoot{{Kind: "volume", ID: root.Volume, Generation: root.Gen}}, &out, archiveOptions{codec: archRaw, workers: 1})
		must(e)
		path := "/tmp/zs-resume/studies/3736/out/legacy.zsa"
		must(os.WriteFile(path, out.Bytes(), 0600))
		v, e := verifyArchives([]string{path})
		must(e)
		if len(v) != 1 || v[0].Status != "verified" {
			t.Fatal("legacy verify")
		}
		from, e := openBundles([]string{path}, false)
		must(e)
		defer closeBundles(from)
		r, e := from.VolumeOpenReader(root.Volume, root.Gen)
		must(e)
		h := sha256.New()
		_, e = io.Copy(h, io.NewSectionReader(r, 0, p.Logical))
		must(e)
		must(r.Close())
		if fmt.Sprintf("%x", h.Sum(nil)) != p.RawSHA {
			t.Fatal("legacy actual full source proof")
		}
		receipt := map[string]any{"archive_sha256": fmt.Sprintf("%x", sha256.Sum256(out.Bytes())), "logical_sha256": p.RawSHA, "volume": root.Volume, "gen": root.Gen, "logical": p.Logical, "bytes": out.Len()}
		rr, e := json.MarshalIndent(receipt, "", "  ")
		must(e)
		must(os.WriteFile("/tmp/zs-resume/studies/3736/out/fixture.json", rr, 0600))
	}
	if !selected {
		t.Fatal("missing actual producer")
	}
}
