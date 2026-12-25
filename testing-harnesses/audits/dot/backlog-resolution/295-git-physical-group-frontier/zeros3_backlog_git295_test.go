package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type git295Version struct {
	raw, meta []byte
	tab       []gitEntry
}
type git295Slice struct {
	group  [32]byte
	off, n int
}

func git295Physical(t *testing.T, data map[[32]byte][]byte, log uint8) (*Store, int64, map[[32]byte][][32]byte) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	// The ordinary native stream writer chunks components above a single
	// packed-record bound. Use actual CDC chunks in both comparison arms.
	physical := map[[32]byte][]byte{}
	split := map[[32]byte][][32]byte{}
	for h, body := range data {
		if len(body) <= maxPackedChunkBytes {
			physical[h] = body
			continue
		}
		ch := newCDCChunker(bytes.NewReader(body))
		for {
			v, e := ch.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				ch.release()
				t.Fatal(e)
			}
			sum := sha256.Sum256(v)
			physical[sum] = bytes.Clone(v)
			split[h] = append(split[h], sum)
		}
		ch.release()
	}
	data = physical
	ids := make([][32]byte, 0, len(data))
	for h := range data {
		ids = append(ids, h)
	}
	slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	batch := make([]compactCandidate, 0, len(ids))
	for _, h := range ids {
		batch = append(batch, compactCandidate{sum: h, size: int64(len(data[h]))})
	}
	read := func(h [32]byte) ([]byte, error) {
		b := data[h]
		if sha256.Sum256(b) != h {
			return nil, fmt.Errorf("exact source")
		}
		return b, nil
	}
	path, entries, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, log))
	if e != nil {
		t.Fatal(e)
	}
	info, verified, e := verifyPackFile(path)
	if e != nil || len(verified) < len(batch) {
		t.Fatal("full native pack verify", e)
	}
	if _, e = s.publishPack(tierHot, path, entries); e != nil {
		t.Fatal(e)
	}
	return s, info.size, split
}
func git295ReadDirectory(b []byte, groups map[[32]byte][]byte) (map[[32]byte]git295Slice, error) {
	count, n := binary.Uvarint(b)
	if n <= 0 || count > uint64(len(b)/66) {
		return nil, fmt.Errorf("count")
	}
	b = b[n:]
	m := make(map[[32]byte]git295Slice, count)
	for i := uint64(0); i < count; i++ {
		if len(b) < 64 {
			return nil, fmt.Errorf("entry")
		}
		var h, g [32]byte
		copy(h[:], b[:32])
		copy(g[:], b[32:64])
		b = b[64:]
		off, n := binary.Uvarint(b)
		if n <= 0 {
			return nil, fmt.Errorf("offset")
		}
		b = b[n:]
		ln, n := binary.Uvarint(b)
		if n <= 0 {
			return nil, fmt.Errorf("length")
		}
		b = b[n:]
		data, ok := groups[g]
		if !ok || off > uint64(len(data)) || ln > uint64(len(data))-off {
			return nil, fmt.Errorf("extent")
		}
		if sha256.Sum256(data[off:off+ln]) != h {
			return nil, fmt.Errorf("member identity")
		}
		m[h] = git295Slice{g, int(off), int(ln)}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return m, nil
}
func TestBacklogGit295PhysicalGroups(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_284_ROOT")
	for _, family := range []string{"hiredis", "versioned"} {
		t.Run(family, func(t *testing.T) {
			var versions []git295Version
			components := map[[32]byte][]byte{}
			for i := 0; i < 4; i++ {
				raw, e := os.ReadFile(filepath.Join(root, fmt.Sprintf("%s-%d.pack", family, i)))
				if e != nil {
					t.Fatal(e)
				}
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				s.repEnsure()
				b := s.newRepBuilder(int64(len(raw)), nil, nil)
				defer b.close()
				b.sink.Abort()
				b.src.mem = make(map[[32]byte][]byte)
				b.sink = b.newSink()
				b.depth = 1
				rep, e := b.encodeGit(bytes.NewReader(raw), int64(len(raw)))
				if e != nil {
					t.Fatal(e)
				}
				id, e := b.finishRep(rep)
				if e != nil {
					t.Fatal(e)
				}
				if e = b.flush(); e != nil {
					t.Fatal(e)
				}
				if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
					t.Fatal(e)
				}
				c := b.env.call(id, rep, 1, nil, io.Discard)
				meta, tab, e := gitTable(c)
				if e != nil {
					t.Fatal(e)
				}
				for _, q := range tab {
					if _, ok := components[q.sha]; !ok {
						b, e := c.getExact(q.sha, q.size)
						if e != nil || sha256.Sum256(b) != q.sha {
							t.Fatal("original component", e)
						}
						components[q.sha] = bytes.Clone(b)
					}
				}
				versions = append(versions, git295Version{raw, meta, tab})
			}
			groups := map[[32]byte][]byte{}
			index := map[[32]byte]git295Slice{}
			type row struct {
				id     [32]byte
				off, n int
			}
			var rows []row
			var group []byte
			pending := map[[32]byte]bool{}
			flush := func() {
				if len(rows) == 0 {
					return
				}
				h := sha256.Sum256(group)
				groups[h] = bytes.Clone(group)
				for _, r := range rows {
					index[r.id] = git295Slice{h, r.off, r.n}
				}
				rows = nil
				group = nil
				clear(pending)
			}
			for _, v := range versions {
				for _, q := range v.tab {
					data := components[q.sha]
					if len(data) > 2048 {
						continue
					}
					if _, ok := index[q.sha]; ok || pending[q.sha] {
						continue
					}
					if len(group) > 0 && len(group)+len(data) > 32<<10 {
						flush()
					}
					rows = append(rows, row{q.sha, len(group), len(data)})
					pending[q.sha] = true
					group = append(group, data...)
				}
				flush()
			}
			ids := make([][32]byte, 0, len(index))
			for h := range index {
				ids = append(ids, h)
			}
			slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
			dir := binary.AppendUvarint(nil, uint64(len(index)))
			for _, h := range ids {
				r := index[h]
				dir = append(dir, h[:]...)
				dir = append(dir, r.group[:]...)
				dir = binary.AppendUvarint(dir, uint64(r.off))
				dir = binary.AppendUvarint(dir, uint64(r.n))
			}
			dh := sha256.Sum256(dir)
			alt := map[[32]byte][]byte{dh: dir}
			for h, b := range groups {
				alt[h] = b
			}
			for h, b := range components {
				if _, ok := index[h]; !ok {
					alt[h] = b
				}
			}
			rng := rand.New(rand.NewPCG(295, 9))
			queries := make([][32]byte, 128)
			for i := range queries {
				queries[i] = ids[rng.IntN(len(ids))]
			}
			for _, mode := range []string{"original", "group4k", "group16k", "group64k"} {
				data, log := components, uint8(0)
				if mode != "original" {
					data = alt
					log = 12
					if mode == "group16k" {
						log = 14
					} else if mode == "group64k" {
						log = 16
					}
				}
				s, size, split := git295Physical(t, data, log)
				var actual map[[32]byte]git295Slice
				if mode != "original" {
					v, e := s.casRead(dh)
					if e != nil || !bytes.Equal(v, dir) {
						t.Fatal("native directory", e)
					}
					actual, e = git295ReadDirectory(v, groups)
					if e != nil {
						t.Fatal(e)
					}
				}
				// Native partial group access returns a verified span or a complete
				// authenticated record; check exact original member digest after slicing.
				read := func(h [32]byte) ([]byte, int, error) {
					if p, ok := actual[h]; ok {
						data, at, _, e := s.casReadSpan(p.group, int64(len(groups[p.group])), int64(p.off), int64(p.n), nil)
						if e != nil {
							return nil, 0, e
						}
						lo := int64(p.off) - at
						if lo < 0 || lo+int64(p.n) > int64(len(data)) {
							return nil, 0, fmt.Errorf("span")
						}
						out := data[lo : lo+int64(p.n)]
						if sha256.Sum256(out) != h {
							return nil, 0, fmt.Errorf("original member proof")
						}
						return out, len(data), nil
					}
					if cs, ok := split[h]; ok {
						var out []byte
						for _, id := range cs {
							b, e := s.casRead(id)
							if e != nil {
								return nil, 0, e
							}
							out = append(out, b...)
						}
						if sha256.Sum256(out) != h {
							return nil, 0, fmt.Errorf("split stream proof")
						}
						return out, len(out), nil
					}
					b, e := s.casRead(h)
					return b, len(b), e
				}
				s.packTrace = &packTrace{}
				tr := s.packTrace
				at := time.Now()
				var decoded, logical int64
				for _, h := range queries {
					b, n, e := read(h)
					if e != nil || !bytes.Equal(b, components[h]) {
						t.Fatal("random exact stream", e)
					}
					decoded += int64(n)
					logical += int64(len(b))
				}
				wall := time.Since(at)
				t.Logf("family=%s mode=%s actual_pack=%d components=%d random128_logical=%d decoded_returned=%d stored_trace=%d readats=%d wall=%s", family, mode, size, len(data), logical, decoded, tr.StoredBytes.Load(), tr.ReadAts.Load(), wall)
				for i, v := range versions {
					var out bytes.Buffer
					e := repGitRebuildSeq(v.meta, v.tab, func(h [32]byte) ([]byte, error) { b, _, e := read(h); return b, e }, &out)
					if e != nil || !bytes.Equal(out.Bytes(), v.raw) {
						t.Fatal("complete physical packed source", mode, i, e)
					}
				}
				if e := s.Close(); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
