package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type catalogRow5058 struct {
	T     string    `json:"t"`
	Key   string    `json:"k"`
	Key64 []byte    `json:"k64"`
	Size  int64     `json:"size"`
	SHA   string    `json:"sha256"`
	Text  string    `json:"v"`
	Data  []byte    `json:"data"`
	Map   [][]int64 `json:"x"`
}

func catalogVisit5058(t *testing.T, a *archiveFile, root archiveRoot, k *volSink, visit func(ftRow)) (int64, int64, int64) {
	t.Helper()
	var count int64
	var prev string
	var keyBytes, valueBytes int64
	for n := root.Line + 1; n < root.Line+root.Lines; n++ {
		b, e := a.line(n)
		if e != nil {
			t.Fatal(e)
		}
		var l catalogRow5058
		if e = json.Unmarshal(b, &l); e != nil || l.T != "rec" {
			t.Fatal(e, l.T)
		}
		key := l.Key
		if l.Key64 != nil {
			if key != "" {
				t.Fatal("two keys")
			}
			key = string(l.Key64)
		}
		if e = recKeyOK(key); e != nil {
			t.Fatal(e)
		}
		if count > 0 && key <= prev {
			t.Fatal("key order")
		}
		want, e := decodeHexSHA256(l.SHA)
		if e != nil {
			t.Fatal(e)
		}
		var v recVal
		if l.Map == nil {
			v.inline = l.Data
			if l.Data == nil {
				v.inline = []byte(l.Text)
			} else if l.Text != "" {
				t.Fatal("two values")
			}
		} else {
			v = recVal{sha: want, size: l.Size, chunks: []chunkSum{}}
			h := sha256.New()
			var off int64
			for _, x := range l.Map {
				if len(x) != 4 || x[0] != off || x[1] <= 0 || x[2] < 0 || x[3] != 0 {
					t.Fatal("catalog chunk geometry", x)
				}
				for rec, left := x[2], x[1]; left > 0; rec++ {
					if rec >= int64(a.content) || a.rec(int(rec))[36] != archChunk {
						t.Fatal("catalog record kind", rec)
					}
					n := int64(a.recLen(int(rec)))
					if n <= 0 || n > left {
						t.Fatal("partial chunk", n, left)
					}
					data, e := a.record(int(rec))
					if e != nil {
						t.Fatal(e)
					}
					sum := [32]byte(a.rec(int(rec)))
					if int64(len(data)) != n || sha256.Sum256(data) != sum {
						t.Fatal("chunk identity")
					}
					if e = k.put(sum, data, false); e != nil {
						t.Fatal(e)
					}
					h.Write(data)
					v.chunks = append(v.chunks, chunkSum{sum, n})
					left -= n
					off += n
				}
			}
			if off != l.Size || hex.EncodeToString(h.Sum(nil)) != l.SHA {
				t.Fatal("chunked value identity")
			}
		}
		if v.length() != l.Size || v.sum() != want {
			t.Fatal("catalog value identity", key)
		}
		raw := v.encode()
		if _, e = recDecode(raw); e != nil {
			t.Fatal(e)
		}
		visit(ftRow{key: key, val: raw})
		count++
		prev = key
		keyBytes += int64(len(key))
		valueBytes += l.Size
	}
	return count, keyBytes, valueBytes
}

// Each level holds at most one prospective final child, or its ordinary
// ftBuilder's unfinished node. Drain completed output immediately instead of
// retaining every lower-level entry. Exact boundary function stays native.
type level5058 struct {
	pending *ftEnt
	builder *ftBuilder
}
type cascade5058 struct {
	s      *Store
	sink   *volSink
	levels []*level5058
	leaf   ftBuilder
}

func newCascade5058(s *Store, k *volSink) *cascade5058 {
	c := &cascade5058{s: s, sink: k}
	c.leaf = ftBuilder{s: s, kind: recMap, sink: k}
	return c
}
func (c *cascade5058) drain(b *ftBuilder) error {
	for _, e := range b.out {
		if err := c.forward(b.level+1, e); err != nil {
			return err
		}
	}
	b.out = b.out[:0]
	return nil
}
func (c *cascade5058) forward(level int, e ftEnt) error {
	if level > ftMaxLevel+1 {
		return fmt.Errorf("tree depth")
	}
	for len(c.levels) < level {
		c.levels = append(c.levels, &level5058{})
	}
	q := c.levels[level-1]
	if q.builder == nil && q.pending == nil {
		q.pending = &e
		return nil
	}
	if q.builder == nil {
		if level > ftMaxLevel {
			return fmt.Errorf("tree depth")
		}
		q.builder = &ftBuilder{s: c.s, kind: recMap, sink: c.sink, level: level}
		if err := q.builder.add(*q.pending); err != nil {
			return err
		}
		q.pending = nil
		if err := c.drain(q.builder); err != nil {
			return err
		}
	}
	if err := q.builder.add(e); err != nil {
		return err
	}
	return c.drain(q.builder)
}
func (c *cascade5058) add(e ftRow) error {
	if err := c.leaf.add(ftEnt{key: e.key, val: e.val}); err != nil {
		return err
	}
	return c.drain(&c.leaf)
}
func (c *cascade5058) finish() (volRef, error) {
	if e := c.leaf.flush(); e != nil {
		return volRef{}, e
	}
	if e := c.drain(&c.leaf); e != nil {
		return volRef{}, e
	}
	for level := 0; level < len(c.levels); level++ {
		q := c.levels[level]
		if q.builder == nil {
			if q.pending == nil {
				return volRef{}, fmt.Errorf("missing level")
			}
			top := q.pending.kid
			for top.level > 0 {
				n, e := c.s.mapNode(recMap, top)
				if e != nil {
					return volRef{}, e
				}
				if len(n.kids) > 1 {
					break
				}
				top = n.kids[0]
			}
			return top, nil
		}
		if e := q.builder.flush(); e != nil {
			return volRef{}, e
		}
		if e := c.drain(q.builder); e != nil {
			return volRef{}, e
		}
	}
	return volRef{}, nil
}
func rowDigest5058(h hash.Hash, k string, v []byte) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(len(k)))
	h.Write(b[:])
	h.Write([]byte(k))
	binary.LittleEndian.PutUint64(b[:], uint64(len(v)))
	h.Write(b[:])
	h.Write(v)
}

func TestRecordCatalogStreaming5058(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsCreate("native catalog reconstruction")
	must(e)
	root := os.Getenv("ZS_SQLITE5003")
	type item struct {
		Key   string
		Value *string
	}
	for round, label := range []string{"base", "settled", "source-holdout"} {
		batch := RecordBatch{Expect: head.Gen, Note: label}
		if label != "source-holdout" {
			f, e := os.Open(filepath.Join(root, label+".jsonl.gz"))
			must(e)
			gz, e := gzip.NewReader(f)
			must(e)
			sc := bufio.NewScanner(gz)
			for sc.Scan() {
				var row item
				must(json.Unmarshal(sc.Bytes(), &row))
				op := RecordOp{Key: row.Key, Op: "delete"}
				if row.Value != nil {
					op.Op = "put"
					op.Value = []byte(*row.Value)
				}
				batch.Ops = append(batch.Ops, op)
			}
			must(sc.Err())
			must(gz.Close())
			must(f.Close())
		} else {
			base := filepath.Join(os.Getenv("ZS_GO_ROOT"), "src")
			n := 0
			must(filepath.WalkDir(base, func(p string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if n >= 256 {
					return fs.SkipAll
				}
				if d.IsDir() || filepath.Ext(p) != ".go" {
					return nil
				}
				b, e := os.ReadFile(p)
				if e != nil {
					return e
				}
				if len(b) > recMaxValue {
					return nil
				}
				k, e := filepath.Rel(base, p)
				if e != nil {
					return e
				}
				batch.Ops = append(batch.Ops, RecordOp{Key: "source/" + k, Op: "put", Value: b})
				n++
				return nil
			}))
			if n != 256 {
				t.Fatal(n)
			}
			batch.Ops = append(batch.Ops, RecordOp{Key: string([]byte{0xfe, 0x01}), Op: "put", Value: []byte{0xff, 0x00, 0xfe}}, RecordOp{Key: "source/empty", Op: "put", Value: []byte{}})
		}
		r, e := s.RecordsCommit(head.ID, &batch)
		must(e)
		head = r.Root
		file := filepath.Join(t.TempDir(), fmt.Sprintf("full-%d.archive", round))
		w, e := os.Create(file)
		must(e)
		st, e := writeArchive(s, nil, []archiveRoot{{Kind: "records", ID: head.ID, Generation: head.Gen}}, w, archiveOptions{codec: archLZMA, workers: 2})
		must(e)
		must(w.Close())
		verified, e := verifyArchives([]string{file})
		must(e)
		if len(verified) != 1 || verified[0].Status != "verified" {
			t.Fatal(verified)
		}
		f, e := os.Open(file)
		must(e)
		info, e := f.Stat()
		must(e)
		a, e := openArchive(f, info.Size(), file)
		must(e)
		if len(a.hdr.Roots) != 1 || a.hdr.External != 0 {
			t.Fatal("standalone archive only")
		}
		ar := a.hdr.Roots[0]
		if ar.Record == nil {
			t.Fatal("missing native root receipt")
		}
		raw, e := a.record(int(*ar.Record))
		must(e)
		recorded, e := parseRecordsRoot(raw)
		must(e)
		if recorded.commit != head.commit || !bytes.Equal(raw, head.raw) {
			t.Fatal("root receipt")
		}
		var stockDigest [32]byte
		for _, mode := range []string{"stock", "cascade"} {
			dest, e := OpenStore(t.TempDir())
			must(e)
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			stats := VolumeCommitStats{}
			sink := dest.newVolSink(head.ValueBytes, &stats)
			h := sha256.New()
			var tree volRef
			var rows []ftRow
			c := newCascade5058(dest, sink)
			nr, kb, vb := catalogVisit5058(t, a, ar, sink, func(row ftRow) {
				rowDigest5058(h, row.key, row.val)
				if mode == "stock" {
					rows = append(rows, row)
				} else {
					must(c.add(row))
				}
			})
			if nr != head.Records || kb != head.KeyBytes || vb != head.ValueBytes {
				t.Fatal("catalog counts")
			}
			if mode == "stock" {
				tree, e = recMap.edit(dest, sink, volRef{}, rows)
			} else {
				tree, e = c.finish()
			}
			must(e)
			must(sink.flush())
			sink.abort()
			if tree != head.tree {
				t.Fatal("canonical tree", mode, tree, head.tree)
			}
			clone := *recorded
			clone.tree = tree
			clone.seal()
			if clone.commit != head.commit || !bytes.Equal(clone.raw, head.raw) {
				t.Fatal("root")
			}
			expected := [32]byte(h.Sum(nil))
			if mode == "stock" {
				stockDigest = expected
			} else if expected != stockDigest {
				t.Fatal("source row identity")
			}
			it := (&ftView{s: dest, kind: recMap, tree: tree}).iter("")
			actual := sha256.New()
			var count int64
			for it.next() {
				rowDigest5058(actual, it.key, it.val)
				count++
			}
			must(it.err())
			if count != nr || [32]byte(actual.Sum(nil)) != expected {
				t.Fatal("native readback")
			}
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			var nodeRaw int64
			var nodeCount int
			for i := 0; i < int(a.hdr.Records); i++ {
				if a.rec(i)[36] == archNode {
					nodeRaw += int64(a.recLen(i))
					nodeCount++
				}
			}
			if nodeRaw != stats.NodeBytes || int64(nodeCount) != stats.NodesNew {
				t.Fatal("exact node bytes/count")
			}
			t.Logf("label=%s mode=%s records=%d node_raw=%d nodes=%d archive_bytes=%d total_alloc=%d wall_ms=%.3f exact=true", label, mode, nr, nodeRaw, nodeCount, st.ArchiveBytes, after.TotalAlloc-before.TotalAlloc, float64(elapsed.Microseconds())/1000)
			must(dest.Close())
		}

		must(f.Close())
	}
}
