package main

import (
	"archive/tar"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func ma3111Tree(t *testing.T, file string) map[string][]byte {
	t.Helper()
	f, e := os.Open(file)
	mustOK(t, e)
	defer f.Close()
	gz, e := gzip.NewReader(f)
	mustOK(t, e)
	defer gz.Close()
	r := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		h, e := r.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		_, p, ok := strings.Cut(h.Name, "/")
		if !ok || p == "" || h.Typeflag != tar.TypeReg || h.Size < 300 || h.Size > 32<<10 {
			continue
		}
		switch filepath.Ext(p) {
		case ".c", ".h", ".md", ".rst", ".txt", ".cmake":
		default:
			continue
		}
		b, e := io.ReadAll(io.LimitReader(r, h.Size))
		mustOK(t, e)
		if int64(len(b)) != h.Size {
			t.Fatal("archive member length changed")
		}
		out[p] = b
	}
	return out
}

type ma3111Frame struct {
	wire []byte
	raw  int
}

func ma3111Group(t *testing.T, pages [][]byte, n, level int) []ma3111Frame {
	t.Helper()
	out := make([]ma3111Frame, 0, (len(pages)+n-1)/n)
	for i := 0; i < len(pages); i += n {
		var raw []byte
		for _, p := range pages[i:min(i+n, len(pages))] {
			raw = binary.LittleEndian.AppendUint32(raw, uint32(len(p)))
			raw = append(raw, p...)
		}
		body := raw
		codec := byte(0)
		if level > 0 {
			var comp bytes.Buffer
			w, e := flate.NewWriter(&comp, level)
			mustOK(t, e)
			_, e = w.Write(raw)
			mustOK(t, e)
			mustOK(t, w.Close())
			if comp.Len() < len(raw) {
				body = comp.Bytes()
				codec = 1
			}
		}
		wire := []byte{codec}
		wire = binary.LittleEndian.AppendUint32(wire, uint32(len(raw)))
		wire = binary.LittleEndian.AppendUint32(wire, uint32(len(body)))
		wire = binary.LittleEndian.AppendUint32(wire, crc32.Checksum(raw, castagnoliTable))
		wire = append(wire, body...)
		out = append(out, ma3111Frame{wire: wire, raw: len(raw)})
	}
	return out
}

func ma3111Save(t *testing.T, frames []ma3111Frame, point []int, pages [][]byte, n int) (int64, int64, int, int) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "verified-shadow.zpg")
	f, e := os.Create(p)
	mustOK(t, e)
	var directory []byte
	var offsets []int64
	var off int64
	for _, frame := range frames {
		directory = binary.LittleEndian.AppendUint64(directory, uint64(off))
		directory = binary.LittleEndian.AppendUint32(directory, uint32(len(frame.wire)))
		offsets = append(offsets, off)
		count, e := f.Write(frame.wire)
		mustOK(t, e)
		if count != len(frame.wire) {
			t.Fatal("short shadow frame")
		}
		off += int64(count)
	}
	_, e = f.Write(directory)
	mustOK(t, e)
	mustOK(t, f.Sync())
	info, e := f.Stat()
	mustOK(t, e)
	verify := func(ix int) int {
		m := frames[ix]
		b := make([]byte, len(m.wire))
		_, e := f.ReadAt(b, offsets[ix])
		mustOK(t, e)
		want := int(binary.LittleEndian.Uint32(b[1:]))
		if want != m.raw || int(binary.LittleEndian.Uint32(b[5:])) != len(b)-13 {
			t.Fatal("shadow framing changed")
		}
		raw := b[13:]
		if b[0] == 1 {
			r := flate.NewReader(bytes.NewReader(raw))
			raw, e = io.ReadAll(io.LimitReader(r, int64(want)+1))
			mustOK(t, e)
			mustOK(t, r.Close())
		}
		if len(raw) != want || crc32.Checksum(raw, castagnoliTable) != binary.LittleEndian.Uint32(b[9:]) {
			t.Fatal("shadow frame proof failed")
		}
		for _, p := range pages[ix*n : min((ix+1)*n, len(pages))] {
			x := int(binary.LittleEndian.Uint32(raw))
			raw = raw[4:]
			if x != len(p) || !bytes.Equal(raw[:x], p) {
				t.Fatal("original namespace page changed")
			}
			_, e := nsParsePage(raw[:x])
			mustOK(t, e)
			raw = raw[x:]
		}
		if len(raw) != 0 {
			t.Fatal("extra shadow bytes")
		}
		return len(b)
	}
	for j := range frames {
		verify(j)
	}
	wire, expanded := 0, 0
	for _, ix := range point {
		frame := ix / n
		wire += verify(frame)
		expanded += frames[frame].raw
	}
	mustOK(t, f.Close())
	return info.Size(), allocatedBytes(p), wire, expanded
}

func TestMA3111ReleaseHistoryPages(t *testing.T) {
	root := os.Getenv("MA3111_FIXTURES")
	if root == "" {
		t.Fatal("missing pinned release fixtures")
	}
	curl := make([]map[string][]byte, 0, 6)
	for minor := 19; minor <= 24; minor++ {
		curl = append(curl, ma3111Tree(t, filepath.Join(root, "lr737", "fixture", fmt.Sprintf("curl-8.%d.0.tar.gz", minor))))
	}
	cmake := make([]map[string][]byte, 0, 2)
	for patch := 5; patch <= 6; patch++ {
		cmake = append(cmake, ma3111Tree(t, filepath.Join(root, "lr735", "fixture", fmt.Sprintf("cmake-4.3.%d.tar.gz", patch))))
	}
	checks := 0
	for _, lane := range []struct {
		name  string
		trees []map[string][]byte
		force bool
	}{{"curl-changed", curl, false}, {"curl-forced", curl, true}, {"cmake-holdout", cmake, false}} {
		t.Run(lane.name, func(t *testing.T) {
			s, _ := df48Store(t)
			defer s.Close()
			type pick struct {
				key  string
				hash [32]byte
			}
			var choose []pick
			for k := range lane.trees[0] {
				all := true
				for _, tree := range lane.trees[1:] {
					if tree[k] == nil {
						all = false
						break
					}
				}
				if all {
					choose = append(choose, pick{k, sha256.Sum256([]byte(k))})
				}
			}
			slices.SortFunc(choose, func(a, b pick) int { return bytes.Compare(a.hash[:], b.hash[:]) })
			choose = choose[:min(640, len(choose))]
			histories := map[string]int{}
			for i, tree := range lane.trees {
				for _, p := range choose {
					key := p.key
					if i > 0 && !lane.force && bytes.Equal(tree[key], lane.trees[i-1][key]) {
						continue
					}
					if i > 0 {
						histories[key]++
					}
					_, e := s.PutObject("b", key, tree[key], "application/octet-stream", nil)
					mustOK(t, e)
				}
			}
			mustOK(t, s.nsConsolidate(true))
			s.mu.Lock()
			g := s.ns.gen
			hist := s.ns.hist
			if g != nil {
				g.acquire()
			}
			s.mu.Unlock()
			if g != nil {
				defer g.release()
			}
			if hist == nil || hist.pages() == 0 || g == nil {
				t.Fatal("no actual checkpoint history pages")
			}
			var pages [][]byte
			rawBytes, archive := 0, 0
			for p := 0; p < hist.pages(); p++ {
				page, e := hist.page(p)
				mustOK(t, e)
				pages = append(pages, append([]byte(nil), page...))
				rawBytes += len(page)
			}
			for _, p := range choose {
				versions, _, e := s.ListVersions("b", p.key)
				mustOK(t, e)
				if len(versions) != histories[p.key] {
					t.Fatal("retained release count changed", p.key)
				}
				archive += len(versions)
				_, got, e := s.GetObject("b", p.key)
				mustOK(t, e)
				if !bytes.Equal(got, lane.trees[len(lane.trees)-1][p.key]) {
					t.Fatal("current version body changed")
				}
			}
			inf, e := g.f.Stat()
			mustOK(t, e)
			var points []int
			rand := rand.New(rand.NewPCG(3111, 5))
			for i := 0; i < 128; i++ {
				points = append(points, rand.IntN(len(pages)))
			}
			for _, arm := range []struct{ n, level int }{{1, 0}, {1, 1}, {1, 6}, {4, 1}, {8, 1}} {
				f := ma3111Group(t, pages, arm.n, arm.level)
				logical, extents, wire, expanded := ma3111Save(t, f, points, pages, arm.n)
				t.Logf("MA3111_LANE lane=%s objects=%d archives=%d pages=%d nsbytes=%d rawpage=%d group=%d level=%d container=%d extents=%d pointwire=%d pointexpanded=%d",
					lane.name, len(choose), archive, len(pages), inf.Size(), rawBytes, arm.n, arm.level, logical, extents, wire, expanded)
				checks++
			}
		})
	}
	t.Logf("MA3111 exact release archive page layouts=%d checked point decodes=%d", checks, checks*128)
}
