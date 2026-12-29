package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

type uniformKey3652 struct {
	ref    volRef
	blocks uint64
}

// The caller supplies a digest-verified map reader. A memo entry is only
// installed after complete independent coverage and child count validation.
func uniformState3652(geo volGeo, root volRef, blocks uint64, kind uint8, budget int, read func(volRef) (*volNode, error)) (bool, int, error) {
	memo := map[uniformKey3652]bool{}
	reads := 0
	var walk func(volRef, uint64) (bool, error)
	walk = func(ref volRef, n uint64) (bool, error) {
		if n == 0 || ref.n == 0 || n > geo.span(int(ref.level)) {
			return false, nil
		}
		k := uniformKey3652{ref, n}
		if memo[k] {
			return true, nil
		}
		if reads >= budget {
			return false, nil
		}
		reads++
		node, e := read(ref)
		if e != nil {
			return false, e
		}
		if node.geo != geo || node.level != int(ref.level) {
			return false, fmt.Errorf("node geometry")
		}
		var pos uint64
		if node.leaf {
			for _, r := range node.rows {
				if r.kind != kind || r.start != pos || r.n > n-pos {
					return false, nil
				}
				pos += r.n
			}
		} else {
			if node.level == 0 {
				return false, fmt.Errorf("inner level")
			}
			span := geo.span(node.level - 1)
			for _, c := range node.kids {
				if pos >= n || uint64(c.slot)*span != pos {
					return false, nil
				}
				want := min(span, n-pos)
				if kind == volData && (c.data != want || c.zero != 0) || kind == volZero && (c.zero != want || c.data != 0) {
					return false, nil
				}
				ok, e := walk(c.ref, want)
				if e != nil || !ok {
					return ok, e
				}
				pos += want
			}
		}
		if pos != n {
			return false, nil
		}
		memo[k] = true
		return true, nil
	}
	ok, e := walk(root, blocks)
	return ok, reads, e
}
func TestActualUniformDAG3652(t *testing.T) {
	b, e := os.ReadFile("/tmp/zs-resume/studies/3649/out/producers.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Path, Pattern string
		WireSHA             string `json:"wire_sha"`
		Blocks              uint64
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) != 3 {
		t.Fatal(e)
	}
	for _, p := range rows {
		t.Run(p.Name, func(t *testing.T) {
			raw, e := os.ReadFile(p.Path)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != p.WireSHA {
				t.Fatal("source identity", e)
			}
			pattern, e := hex.DecodeString(p.Pattern)
			if e != nil {
				t.Fatal(e)
			}
			geo, _ := (VolumeGeometry{}).geo()
			chunk := bytes.Repeat(pattern, (64<<10)/len(pattern))
			sum := sha256.Sum256(chunk)
			store := map[volRef][]byte{}
			type key struct {
				level int
				n     uint64
			}
			memo := map[key]volChild{}
			var build func(int, uint64) volChild
			build = func(level int, n uint64) volChild {
				k := key{level, n}
				if v, ok := memo[k]; ok {
					return v
				}
				node := &volNode{geo: geo, level: level, leaf: level == 0}
				if level == 0 {
					for at := uint64(0); at < n; {
						x := min(n-at, uint64(len(chunk))/uint64(geo.block()))
						node.rows = append(node.rows, volRow{start: at, n: x, sum: sum, clen: uint32(len(chunk)), kind: volData, log: geo.blockLog})
						at += x
					}
				} else {
					span := geo.span(level - 1)
					for at := uint64(0); at < n; {
						x := min(span, n-at)
						node.kids = append(node.kids, volKid{slot: int(at / span), volChild: build(level-1, x)})
						at += x
					}
				}
				body := node.encode()
				ref := volRef{sum: sha256.Sum256(body), n: uint32(len(body)), level: uint8(level)}
				store[ref] = body
				out := volChild{ref: ref, data: n}
				memo[k] = out
				return out
			}
			level := 0
			for geo.span(level) < p.Blocks {
				level++
			}
			root := build(level, p.Blocks)
			read := func(ref volRef) (*volNode, error) {
				b, ok := store[ref]
				if !ok || len(b) != int(ref.n) || sha256.Sum256(b) != ref.sum {
					return nil, fmt.Errorf("missing or corrupt exact node")
				}
				return parseVolNode(b, geo, int(ref.level))
			}
			ok, reads, e := uniformState3652(geo, root.ref, p.Blocks, volData, 4096, read)
			if e != nil || !ok || reads != len(store) {
				t.Fatal("actual uniform proof", ok, reads, len(store), e)
			}
			var bytesStored int
			for _, v := range store {
				bytesStored += len(v)
			}
			t.Logf("actual source blocks=%d logical=%d existing distinct map nodes=%d metadata bytes=%d data chunk=%d independent verified uniform reads=%d", p.Blocks, p.Blocks*uint64(geo.block()), len(store), bytesStored, len(chunk), reads)
			if ok, _, e = uniformState3652(geo, root.ref, p.Blocks, volZero, 4096, read); ok || e != nil {
				t.Fatal("wrong state accepted")
			}
			if ok, _, e = uniformState3652(geo, root.ref, p.Blocks, volData, 1, read); ok || e != nil {
				t.Fatal("budget fallback")
			}
			for k, v := range store {
				if k.level == 0 {
					delete(store, k)
					if ok, _, e = uniformState3652(geo, root.ref, p.Blocks, volData, 4096, read); ok || e == nil {
						t.Fatal("missing leaf accepted")
					}
					store[k] = v
					break
				}
			}
			n, e := read(root.ref)
			if e != nil {
				t.Fatal(e)
			}
			if !n.leaf {
				n.kids[0].data--
				body := n.encode()
				ref := volRef{sum: sha256.Sum256(body), n: uint32(len(body)), level: root.ref.level}
				store[ref] = body
				if ok, _, _ := uniformState3652(geo, ref, p.Blocks, volData, 4096, read); ok {
					t.Fatal("parent count contradiction accepted")
				}
			}
		})
	}
}
